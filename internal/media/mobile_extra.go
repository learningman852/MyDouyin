//go:build (ios || android) && !tvcore

package media

import (
	"context"
	"errors"
	"time"
)

// The phone's system player has no loudness hook: levelling is left off.
func (l *Live) SetLoudnessNorm(bool)         {}
func (l *Live) SetLoudnessMeta(LoudnessMeta) {}

// Duration is the stream's length once the system player knows it.
func (l *Live) Duration() time.Duration { return l.ViewDuration() }

// SABRSupportsAV1 is false: YouTube's AV1 is not asked for on a phone.
func SABRSupportsAV1() bool { return false }

// errNoMusic is why a 图文 post plays silent on a phone: its music is not
// played there yet, and the pictures show without it.
var errNoMusic = errors.New("media: 手机版暂不播放图文配乐")

// Music is a 图文 post's background audio, which phones do not play yet.
type Music struct{}

func OpenMusic(context.Context, string, StreamOptions, time.Duration, time.Duration) (*Music, error) {
	return nil, errNoMusic
}

func (m *Music) Play()                   {}
func (m *Music) Pause()                  {}
func (m *Music) SetMuted(bool)           {}
func (m *Music) SetVolume(float64)       {}
func (m *Music) SetLoudnessNorm(bool)    {}
func (m *Music) Position() time.Duration { return 0 }
func (m *Music) Duration() time.Duration { return 0 }
func (m *Music) Playing() bool           { return false }
func (m *Music) Err() error              { return errNoMusic }
func (m *Music) Close()                  {}
