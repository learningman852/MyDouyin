//go:build (ios || android) && !tvcore

// Phones play with the system's player through MyGo's videoplayer plugin:
// AVPlayer on iOS, MediaPlayer on Android. Its view is a native view that
// shows under the window's content where ui.WebView places it; the stream
// reaches it through the same loopback proxy (proxy.go) as on Windows, which
// adds Douyin's headers and decrypts Hongguo's CENC streams.
package media

import (
	"context"
	"errors"
	"image"
	"io"
	"math"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/videoplayer"
	"github.com/egoist/mygo/ui"
)

// NativeAvailable is false on phones: the picture is the plugin's view,
// which the app places through Live.View, not an AVPlayerLayer of its own.
const NativeAvailable = false

// ErrNoSystemPlayer is never the reason on phones; both systems play video.
var ErrNoSystemPlayer = errors.New("media: the system has no media framework that plays video")

// PreferH264 prefers H.264 HLS variants, which every phone decodes.
const PreferH264 = true

var (
	hostMu  sync.Mutex
	hostWin *mygo.Window
)

// SetHostWindow names the window whose native UI shows the players' views.
func SetHostWindow(w *mygo.Window) {
	hostMu.Lock()
	hostWin = w
	hostMu.Unlock()
}

func hostWindow() *mygo.Window {
	hostMu.Lock()
	defer hostMu.Unlock()
	return hostWin
}

const preloadHeadBytes = 6 << 20

// WarmVideo registers a loopback route ahead, buffering the video's head.
type WarmVideo struct {
	mu       sync.Mutex
	done     chan struct{}
	cancel   context.CancelFunc
	proxyURL string
	release  func()
	err      error
	closed   bool
	opened   bool
}

func PreloadVideo(source string, headers map[string]string) *WarmVideo {
	return PreloadStream(context.Background(), source, StreamOptions{Headers: headers})
}

func PreloadStream(ctx context.Context, source string, opts StreamOptions) *WarmVideo {
	if source == "" {
		return nil
	}
	norm, isLocal, err := normalizeLocalSource(source)
	if err != nil || isLocal {
		return nil
	}
	if len(opts.DecryptKey) != 0 && len(opts.DecryptKey) != 16 {
		return nil
	}
	wctx, cancel := context.WithCancel(ctx)
	w := &WarmVideo{done: make(chan struct{}), cancel: cancel}
	o := StreamOptions{Client: opts.Client, HeadBytes: preloadHeadBytes}
	if len(opts.Headers) > 0 {
		o.Headers = make(map[string]string, len(opts.Headers))
		for k, v := range opts.Headers {
			o.Headers[k] = v
		}
	}
	if len(opts.DecryptKey) > 0 {
		o.DecryptKey = append([]byte(nil), opts.DecryptKey...)
	}
	go func() {
		defer close(w.done)
		pu, rel, rerr := localProxy.registerOptions(wctx, norm, o, true)
		w.mu.Lock()
		if w.closed {
			w.mu.Unlock()
			if rel != nil {
				rel()
			}
			return
		}
		w.proxyURL, w.release, w.err = pu, rel, rerr
		w.mu.Unlock()
	}()
	return w
}

func (w *WarmVideo) Close() {
	if w == nil {
		return
	}
	w.mu.Lock()
	if w.closed {
		w.mu.Unlock()
		return
	}
	w.closed = true
	cancel, rel := w.cancel, w.release
	w.release = nil
	w.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if rel != nil {
		rel()
	}
}

func (w *WarmVideo) Open() (*Live, error) { return w.OpenContext(context.Background(), false) }

func (w *WarmVideo) OpenContext(ctx context.Context, _ bool) (*Live, error) {
	if w == nil {
		return nil, errors.New("media: nil warm video")
	}
	select {
	case <-w.done:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	w.mu.Lock()
	if w.closed || w.opened {
		w.mu.Unlock()
		return nil, errors.New("media: video preload already consumed or closed")
	}
	if w.err != nil || w.proxyURL == "" {
		err := w.err
		w.mu.Unlock()
		if err == nil {
			err = errors.New("media: video preload failed")
		}
		return nil, err
	}
	w.opened = true
	pu, rel := w.proxyURL, w.release
	w.release = nil
	w.mu.Unlock()
	return newLive(pu, rel, true), nil
}

// Live is a stream played by the plugin's player, made as the app first
// shows it (View), on the main thread.
type Live struct {
	mu      sync.Mutex
	source  string
	release func()
	vod     bool
	player  *videoplayer.Player
	failed  error
	state   videoplayer.State
	paused  bool
	closed  bool
	loop    bool
	speed   float64
	volume  float64
	muted   bool
	// pending is a seek asked for before the player was made or ready.
	pending    time.Duration
	hasPending bool
	seekUntil  time.Time
}

func newLive(source string, release func(), vod bool) *Live {
	return &Live{source: source, release: release, vod: vod, paused: true, speed: 1, volume: 1, muted: true}
}

func OpenLiveWithOptions(ctx context.Context, source string, opts StreamOptions) (*Live, error) {
	return openStreamOptions(ctx, source, opts, false)
}
func OpenNative(ctx context.Context, source string, headers map[string]string, vod bool) (*Live, error) {
	return openStreamOptions(ctx, source, StreamOptions{Headers: headers}, vod)
}
func OpenVideo(ctx context.Context, source string, headers map[string]string) (*Live, error) {
	return openStreamOptions(ctx, source, StreamOptions{Headers: headers}, true)
}
func OpenVideoWithOptions(ctx context.Context, source string, opts StreamOptions) (*Live, error) {
	return openStreamOptions(ctx, source, opts, true)
}
func OpenNativeWithOptions(ctx context.Context, source string, opts StreamOptions, vod bool) (*Live, error) {
	return openStreamOptions(ctx, source, opts, vod)
}

func openStreamOptions(ctx context.Context, source string, opts StreamOptions, vod bool) (*Live, error) {
	if source == "" {
		return nil, errors.New("media: empty stream address")
	}
	if len(opts.DecryptKey) != 0 && len(opts.DecryptKey) != 16 {
		return nil, errors.New("media: decrypt key must be 16 bytes")
	}
	norm, isLocal, err := normalizeLocalSource(source)
	if err != nil {
		return nil, err
	}
	if isLocal {
		if len(opts.DecryptKey) != 0 {
			return nil, errors.New("media: encrypted local files are not supported")
		}
		return newLive(norm, nil, vod), nil
	}
	proxyURL, rel, err := localProxy.registerOptions(ctx, norm, opts, vod)
	if err != nil {
		return nil, err
	}
	return newLive(proxyURL, rel, vod), nil
}

// View is the player's native view, for ui.WebView; it is made the first
// time, on the main thread. Nil once closed or when it cannot be made.
func (l *Live) View() ui.NativeWebView {
	l.mu.Lock()
	if l.closed || l.failed != nil {
		l.mu.Unlock()
		return nil
	}
	if l.player != nil {
		p := l.player
		l.mu.Unlock()
		return p
	}
	src, loop, paused := l.source, l.loop, l.paused
	l.mu.Unlock()
	w := hostWindow()
	if w == nil {
		return nil
	}
	// AutoPlay: Android's player drops a play before it is prepared.
	p, err := videoplayer.New(w, src, videoplayer.Options{Loop: loop, AutoPlay: !paused})
	l.mu.Lock()
	defer l.mu.Unlock()
	if err != nil {
		l.failed = err
		return nil
	}
	if l.closed {
		p.Destroy()
		return nil
	}
	l.player = p
	p.OnState(l.onState)
	l.applyLocked()
	if !paused {
		p.Play()
	}
	return p
}

func (l *Live) onState(s videoplayer.State) {
	l.mu.Lock()
	defer l.mu.Unlock()
	was := l.state.Ready
	l.state = s
	if l.closed || l.player == nil {
		return
	}
	if s.Ready && !was {
		// What was asked before it could play, which Android's player
		// drops: the speed, then playing (or not, past its auto play).
		if l.speed != 1 {
			l.player.SetRate(l.speed)
		}
		if l.paused && s.Playing {
			l.player.Pause()
		} else if !l.paused && !s.Playing && !s.Ended {
			l.player.Play()
		}
	}
	if s.Ready && l.hasPending {
		l.hasPending = false
		l.player.Seek(l.pending)
		l.seekUntil = time.Now().Add(time.Second)
	}
	if s.Ended && l.loop && !l.paused {
		l.player.Seek(0)
		l.player.Play()
	}
}

func (l *Live) applyLocked() {
	if l.player == nil {
		return
	}
	v := l.volume
	if l.muted {
		v = 0
	}
	l.player.SetVolume(v)
	if l.speed != 1 {
		l.player.SetRate(l.speed)
	}
}

// ViewState tells how the plugin's player goes: whether it shows a picture
// yet, its size, and why it cannot play.
func (l *Live) ViewState() (ready bool, w, h int, err error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.failed != nil {
		return false, 0, 0, l.failed
	}
	if l.state.Error != "" {
		return false, 0, 0, errors.New(l.state.Error)
	}
	return l.state.Ready, l.state.Width, l.state.Height, nil
}

// ViewDuration is the video's length, 0 until known.
func (l *Live) ViewDuration() time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.state.Duration
}

// ViewEnded tells it played to its end.
func (l *Live) ViewEnded() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.state.Ended && !l.loop
}

func (l *Live) Player() *ui.VideoPlayer { return nil }
func (l *Live) Sync()                   {}

func (l *Live) Position() time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.hasPending {
		return l.pending
	}
	return l.state.Position
}

func (l *Live) Play() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return
	}
	l.paused = false
	if l.player != nil {
		l.applyLocked()
		l.player.Play()
	}
}

func (l *Live) Pause() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return
	}
	l.paused = true
	if l.player != nil {
		l.player.Pause()
	}
}

func (l *Live) SetSpeed(speed float64) {
	if math.IsNaN(speed) || math.IsInf(speed, 0) || speed <= 0 {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.speed = speed
	if l.player != nil {
		l.player.SetRate(speed)
	}
}

func (l *Live) SetMuted(muted bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.muted = muted
	l.applyLocked()
}

func (l *Live) SetVolume(volume float64) {
	if math.IsNaN(volume) || math.IsInf(volume, 0) {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.volume = max(0, min(1, volume))
	l.applyLocked()
}

func (l *Live) Seeking() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.hasPending || time.Now().Before(l.seekUntil)
}

func (l *Live) Seek(at time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return
	}
	at = max(0, at)
	if d := l.state.Duration; d > 0 {
		at = min(at, max(0, d-time.Millisecond))
	}
	if l.player == nil || !l.state.Ready {
		l.pending, l.hasPending = at, true
		return
	}
	l.hasPending = false
	l.state.Position = at
	l.state.Ended = false
	l.seekUntil = time.Now().Add(time.Second)
	l.player.Seek(at)
}

func (l *Live) Rewind() error {
	l.Seek(0)
	return nil
}

func (l *Live) Frame() (ui.VideoFrame, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return ui.VideoFrame{}, io.EOF
	}
	if l.state.Error != "" {
		return ui.VideoFrame{}, errors.New(l.state.Error)
	}
	if l.vod && l.state.Ended && !l.loop {
		return ui.VideoFrame{}, io.EOF
	}
	return ui.VideoFrame{Duration: time.Second / 30}, nil
}

func (l *Live) Next() (ui.VideoFrame, error) { return l.Frame() }

func (l *Live) SetLoop(loop bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.loop = loop
}

func (l *Live) WaitReady() (int, int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return 0, 0, io.EOF
	}
	return l.state.Width, l.state.Height, nil
}

func (l *Live) UntilEnd() time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.vod || l.closed || l.state.Duration <= 0 {
		return time.Hour
	}
	return max(0, l.state.Duration-l.state.Position)
}

func (l *Live) UsePixels() error { return nil }

func (l *Live) Snapshot() (*image.RGBA, error) {
	return nil, errors.New("media: the phone's player draws the video itself")
}

func (l *Live) Close() error {
	l.mu.Lock()
	if l.closed {
		l.mu.Unlock()
		return nil
	}
	l.closed = true
	p := l.player
	l.player = nil
	rel := l.release
	l.release = nil
	l.mu.Unlock()
	if p != nil {
		p.Destroy()
	}
	if rel != nil {
		rel()
	}
	return nil
}

// Layer is macOS's AVPlayerLayer; phones show the plugin's view instead.
type Layer struct{}

func (l *Live) NewLayer() (*Layer, error) {
	return nil, errors.New("media: native video layers are unavailable on phones")
}
func (l *Layer) PlaceIn(window uintptr, picture, clip ui.Rect, cover bool, radius float32) error {
	return errors.New("media: native video layers are unavailable on phones")
}
func (l *Layer) Ready() bool                   { return false }
func (l *Layer) Hidden() bool                  { return false }
func (l *Layer) VisibleIn(window uintptr) bool { return false }
func (l *Layer) Hide(window uintptr)           {}
func (l *Layer) Close()                        {}

// File is a local mp4 decoded into frames, which phones do not do: their
// videos stream through Live.
type File struct {
	W, H     int
	Duration time.Duration
}

var errNoDecoder = errors.New("media: decoding files to frames is not available on phones")

func Open(path string) (*File, error) { return nil, errNoDecoder }
func (f *File) Close()                {}

type VideoDecoder struct{}

func (f *File) Video() (*VideoDecoder, error)        { return nil, errNoDecoder }
func (v *VideoDecoder) Rewind() error                { return errNoDecoder }
func (v *VideoDecoder) RewindTo(time.Duration) error { return errNoDecoder }
func (v *VideoDecoder) Next() (ui.VideoFrame, error) { return ui.VideoFrame{}, io.EOF }
func (v *VideoDecoder) Close() error                 { return nil }

type AudioDecoder struct{}

func (f *File) Audio() (*AudioDecoder, error)       { return nil, errNoDecoder }
func (a *AudioDecoder) SampleRate() int             { return 48000 }
func (a *AudioDecoder) Channels() int               { return 2 }
func (a *AudioDecoder) Len() int64                  { return 0 }
func (a *AudioDecoder) SetPosition(int64) error     { return errNoDecoder }
func (a *AudioDecoder) Read([]float32) (int, error) { return 0, io.EOF }
func (a *AudioDecoder) Close() error                { return nil }
