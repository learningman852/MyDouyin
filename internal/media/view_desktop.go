//go:build (darwin && !ios) || windows

package media

import (
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// SetHostWindow is for phones, whose players show in the window's native UI.
func SetHostWindow(*mygo.Window) {}

// View is the phone player's native view: desktops draw Live themselves.
func (l *Live) View() ui.NativeWebView { return nil }

// ViewState is the phone player's state: desktops have no such player.
func (l *Live) ViewState() (ready bool, w, h int, err error) { return false, 0, 0, nil }

// ViewDuration and ViewEnded are the phone player's; zero on desktops.
func (l *Live) ViewDuration() time.Duration { return 0 }
func (l *Live) ViewEnded() bool             { return false }
