package app

import (
	"log"
	"os"
	"runtime"
	"strconv"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// isMobile is true on iPhones, iPads and Android: one full-screen window,
// fingers rather than a pointer, and no keyboard to count on.
const isMobile = runtime.GOOS == "ios" || runtime.GOOS == "android"

// mobileWebUA is the user agent of phones' web views: a desktop browser's,
// so Douyin and TikTok serve the desktop pages whose scripts the app signs
// and logs in through, as on macOS (WebKit) and Windows (Chromium).
var mobileWebUA = map[string]string{
	"ios":     "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko)",
	"android": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 Safari/537.36",
}[runtime.GOOS]

// webPage is o as phones need it; desktops take o as it is.
func webPage(o mygo.PageOptions) mygo.PageOptions {
	if !isMobile {
		return o
	}
	o.UserAgent = mobileWebUA
	if runtime.GOOS == "android" {
		o.UserAgentSuffix = "" // Chrome's own ends the user agent
	} else if o.UserAgentSuffix == "" {
		o.UserAgentSuffix = safariUA
	}
	return o
}

// mobileState is what the phone's layout keeps of its own.
type mobileState struct {
	search       bool    // the search field shows under the bar
	downX, downY float32 // where the finger went down on the picture
	down         bool
}

// mobileStart sets the app up for a phone: one window filling the screen,
// opening on 推荐 (引力场's rings need a desktop's room), the state kept as
// the app goes to the background, which is all the end a phone's app gets.
func (a *app) mobileStart() {
	mygo.SetOrientations(mygo.OrientationPortrait)
	if a.mode != modeHongguo && len(a.pages) == 1 && a.pages[0] == a.home && a.feed != nil {
		a.pages = []*page{a.feed}
	}
	go a.mobileDiag()
	mygo.Power.OnSuspend(func() {
		a.post(func() {
			if !a.paused {
				a.paused = true
				a.sync()
			}
			a.keepWatched()
			a.keepTTSeen()
			a.saveSettings()
		})
	})
}

type mobileTab struct {
	label string
	page  *page
}

func (a *app) mobileTabs() []mobileTab {
	var tabs []mobileTab
	add := func(label string, p *page) {
		if p != nil {
			tabs = append(tabs, mobileTab{label, p})
		}
	}
	if a.isTikTok() {
		add("For You", a.ttFeed)
		add("关注", a.ttFollow)
		add("直播", a.ttLive)
		return tabs
	}
	add("推荐", a.feed)
	add("精选", a.picks)
	add("关注", a.follow)
	add("朋友", a.friends)
	add("直播", a.live)
	add("短剧", a.drama)
	add("引力场", a.home)
	return tabs
}

// mobileView is Douyin's and TikTok's pages on a phone: a bar of the pages
// across the top, then the video filling the rest, or the covers.
func (a *app) mobileView(c *ui.Context, p *page) {
	_, h := c.Size()
	ui.Column(c.Key("m-root")).Fill().Children(func() {
		a.mobileBar(c, p)
		if a.m.search {
			ui.Row(c.Key("m-search")).Height(44).Padding(4, 10, 4, 10).Gap(8).AlignItems(ui.Center).Children(func() {
				in := ui.TextInput(c.Key("m-search-in"), &a.query).Bind(&a.searchBox).Grow(1).Height(36).
					Placeholder("搜索你感兴趣的内容").Label("搜索").ReturnKey(ui.ReturnSearch)
				if in.Submitted() {
					a.m.search = false
					a.search(a.query)
				}
				if ui.Button(c.Key("m-search-go"), "搜索").Clicked() {
					a.m.search = false
					a.search(a.query)
				}
			})
		}
		ui.Column(c.Key("m-body")).Grow(1).Children(func() {
			switch {
			case p.plays():
				ui.Row(c.Key("m-stage")).Grow(1).AlignItems(ui.Stretch).Children(func() { a.stage(c, p) })
			case a.isHome(p):
				ui.Box(c.Key("m-orbit")).Grow(1).Clip().Children(func() { a.orbitView(c) })
			default:
				switch {
				case p == a.picks:
					a.tabsRow(c)
				case p == a.follow:
					a.followsRow(c)
				case a.isMine(p):
					a.mineHeader(c)
				case p.user != nil:
					a.profileHeader(c, *p.user, false)
				case len(p.users) > 0:
					a.usersRow(c.Key("users"), p.users)
				}
				ui.Row(c.Key("m-grid")).Grow(1).Padding(0, 6, 6, 6).AlignItems(ui.Stretch).Children(func() { a.grid(c, p) })
			}
		})
	})
	if a.sheet != nil && p.plays() {
		// A tap above the comments puts them away, as in Douyin's app.
		ui.Box(c.Key("m-comments-away")).Absolute().Top(0).Left(0).Right(0).Height(h * 0.34).ZIndex(49).
			HandleInput(func(ev ui.InputEvent) bool {
				if ev.Kind == ui.InputPointerUp && !ev.Canceled {
					a.sheet = nil
				}
				return ev.Kind == ui.InputPointerDown || ev.Kind == ui.InputPointerUp
			})
		ui.Row(c.Key("m-comments")).Absolute().Left(0).Right(0).Bottom(0).Height(h * 0.66).ZIndex(50).
			Justify(ui.Center).AlignItems(ui.Stretch).Children(func() { a.commentPanel(c, a.sheet) })
	}
}

func (a *app) mobileBar(c *ui.Context, p *page) {
	ui.Row(c.Key("m-bar")).Height(46).PaddingX(4).Gap(2).AlignItems(ui.Center).Children(func() {
		if len(a.pages) > 1 || p.grid && p.playing {
			if iconButton(c.Key("m-back"), iconBack, 18, pal.text, "返回").Clicked() {
				a.back()
			}
		} else {
			b := ui.ButtonBase(c.Key("m-brand")).Size(36, 36).Center().Radius(10).FocusRing(false).Label("切换模式")
			b.Children(func() { ui.Image(c, a.brandLogo()).Size(24, 24) })
			if b.Clicked() {
				a.brandMenuOpen = !a.brandMenuOpen
			}
		}
		ui.ScrollHorizontal(c.Key("m-tabs")).Grow(1).Shrink(1).MinWidth(0).Height(46).Gap(14).PaddingX(6).AlignItems(ui.Center).Children(func() {
			if len(a.pages) > 1 {
				ui.Text(c, p.title).FontSize(16).FontWeight(700).TextColor(pal.strong).SingleLine()
				return
			}
			root := a.pages[0]
			for _, t := range a.mobileTabs() {
				on := t.page == root
				b := ui.ButtonBase(c.Key("m-tab:" + t.label)).Column().Gap(3).AlignItems(ui.Center).FocusRing(false).Label(t.label)
				b.Children(func() {
					ui.Text(c, t.label).FontSize(16).FontWeight(onOff(on, 700, 500)).TextColor(onOff(on, pal.strong, pal.muted)).SingleLine()
					bar := ui.Box(c).Width(16).Height(2).Radius(1)
					if on {
						bar.Background(pal.accent)
					}
				})
				if b.Clicked() {
					a.root(t.page)
				}
			}
		})
		if iconButton(c.Key("m-search-btn"), iconSearch, 18, pal.text, "搜索").Clicked() {
			a.m.search = !a.m.search
		}
		switch {
		case a.signedIn || a.me.Name != "":
			b := ui.ButtonBase(c.Key("m-me")).Size(34, 34).Center().Radius(999).FocusRing(false).Label("我的")
			b.Children(func() { a.avatar(c, pal, a.me.Avatar, a.me.Name, 26) })
			if b.Clicked() {
				if a.mine[a.mineTab] != nil {
					a.showMine(a.mineTab)
				}
			}
		case a.c != nil || a.isTikTok():
			if iconButton(c.Key("m-login"), iconUser, 18, pal.text, "登录").Clicked() {
				a.openActiveLogin()
			}
		}
		if iconButton(c.Key("m-settings"), iconSettings, 18, pal.text, "设置").Clicked() {
			a.settingsOpen = true
		}
	})
}

// mobileTap takes the picture's input on a phone: a tap pauses or plays,
// a finger swept up or down goes to the next video or the last.
func (a *app) mobileTap(ev ui.InputEvent) bool {
	switch ev.Kind {
	case ui.InputPointerDown:
		if ev.Button != 0 {
			return false
		}
		a.m.down, a.m.downX, a.m.downY = true, ev.X, ev.Y
		return true
	case ui.InputPointerUp:
		if !a.m.down {
			return false
		}
		a.m.down = false
		dx, dy := ev.X-a.m.downX, ev.Y-a.m.downY
		switch {
		case dy*dy > dx*dx && (dy > 48 || dy < -48):
			if dy < 0 {
				a.step(1)
			} else {
				a.step(-1)
			}
		case !ev.Canceled && dx*dx+dy*dy < 20*20:
			a.toggle()
		}
		return true
	}
	return false
}

// commentPanelWidth is the comments' width: beside the video on desktops,
// across the screen on a phone.
func commentPanelWidth(c *ui.Context) float32 {
	if isMobile {
		w, _ := c.Size()
		return max(280, w-8)
	}
	return 360
}

// hgMobileView is Hongguo on a phone: its roots across the top bar, the
// page under it filling the screen.
func (a *app) hgMobileView(c *ui.Context, h *hgApp) {
	if h.root == hgRootOrbit && h.top() == nil {
		a.hgSelectRoot(hgRootDiscover) // 引力场's rings need a desktop's room
	}
	ui.Column(c.Key("hg-m-root")).Fill().Children(func() {
		ui.Row(c.Key("hg-m-bar")).Height(46).PaddingX(4).Gap(2).AlignItems(ui.Center).Children(func() {
			top := h.top()
			if top != nil {
				if iconButton(c.Key("hg-m-back"), iconBack, 18, pal.text, "返回").Clicked() {
					a.hgPop()
				}
			} else {
				b := ui.ButtonBase(c.Key("hg-m-brand")).Size(36, 36).Center().Radius(10).FocusRing(false).Label("切换模式")
				b.Children(func() { ui.Image(c, a.brandLogo()).Size(24, 24) })
				if b.Clicked() {
					a.brandMenuOpen = !a.brandMenuOpen
				}
			}
			ui.ScrollHorizontal(c.Key("hg-m-tabs")).Grow(1).Shrink(1).MinWidth(0).Height(46).Gap(14).PaddingX(6).AlignItems(ui.Center).Children(func() {
				if top != nil {
					ui.Text(c, top.title).FontSize(16).FontWeight(700).TextColor(pal.strong).SingleLine()
					return
				}
				for _, t := range []struct {
					label string
					root  hgRootKind
				}{{"发现", hgRootDiscover}, {"榜单", hgRootRank}, {"分类", hgRootFilter}, {"上新", hgRootNew}, {"追剧", hgRootTrack}} {
					on := h.root == t.root
					b := ui.ButtonBase(c.Key("hg-m-tab:" + t.label)).Column().Gap(3).AlignItems(ui.Center).FocusRing(false).Label(t.label)
					b.Children(func() {
						ui.Text(c, t.label).FontSize(16).FontWeight(onOff(on, 700, 500)).TextColor(onOff(on, pal.strong, pal.muted)).SingleLine()
						bar := ui.Box(c).Width(16).Height(2).Radius(1)
						if on {
							bar.Background(pal.accent)
						}
					})
					if b.Clicked() {
						a.hgSelectRoot(t.root)
					}
				}
			})
			if iconButton(c.Key("hg-m-search-btn"), iconSearch, 18, pal.text, "搜索").Clicked() {
				a.m.search = !a.m.search
			}
			if iconButton(c.Key("hg-m-settings"), iconSettings, 18, pal.text, "设置").Clicked() {
				a.settingsOpen = true
			}
		})
		if a.m.search {
			ui.Row(c.Key("hg-m-search")).Height(44).Padding(4, 10, 4, 10).Gap(8).AlignItems(ui.Center).Children(func() {
				in := ui.TextInput(c.Key("hg-m-search-in"), &h.query).Bind(&h.searchBox).Grow(1).Height(36).
					Placeholder("搜索短剧、漫剧、演员…").Label("搜索").ReturnKey(ui.ReturnSearch)
				if in.Submitted() {
					a.m.search = false
					a.hgSearch(h.query)
				}
				if ui.Button(c.Key("hg-m-search-go"), "搜索").Clicked() {
					a.m.search = false
					a.hgSearch(h.query)
				}
			})
		}
		ui.Column(c.Key("hg-m-body")).Grow(1).Children(func() {
			if h.svc == nil && h.err != "" {
				a.hgInitErrorView(c, h)
				return
			}
			if p := h.top(); p != nil {
				switch p.kind {
				case hgPageSearch:
					a.hgSearchView(c, h, p)
				case hgPageDetail:
					a.hgDetailView(c, h, p)
				case hgPagePerson:
					a.hgPersonView(c, h, p)
				case hgPagePlayer:
					a.hgPlayerView(c, h, p)
				}
				return
			}
			switch h.root {
			case hgRootDiscover:
				a.hgDiscoverView(c, h)
			case hgRootRank:
				a.hgRankView(c, h)
			case hgRootFilter:
				a.hgFilterView(c, h)
			case hgRootNew:
				a.hgNewView(c, h)
			case hgRootTrack:
				a.hgTrackView(c, h)
			}
		})
	})
}

// mobileDiag logs, every few seconds of the app's first minutes, what the
// video showing does: the logs of a simulator or of adb logcat (tag mygo)
// are how a phone's build is checked. DY_AUTOSTEP=n (the simulator's
// SIMCTL_CHILD_DY_AUTOSTEP) also goes to the next video every n seconds,
// a swipe no simulator's tool makes.
func (a *app) mobileDiag() {
	step, _ := strconv.Atoi(os.Getenv("DY_AUTOSTEP"))
	start := time.Now()
	lastStep := start
	for i := 0; time.Since(start) < 4*time.Minute; i++ {
		time.Sleep(5 * time.Second)
		doStep := step > 0 && time.Since(lastStep) >= time.Duration(step)*time.Second
		if doStep {
			lastStep = time.Now()
		}
		a.post(func() {
			log.Printf("mobile diag: %s", a.mobileDiagLine())
			if doStep {
				log.Printf("mobile diag: auto step")
				a.step(1)
			}
		})
	}
}

func (a *app) mobileDiagLine() string {
	if a.mode == modeHongguo {
		return "mode hongguo"
	}
	if len(a.pages) == 0 {
		return "no page"
	}
	p := a.cur()
	line := "page " + strconv.Quote(p.title) + " idx " + strconv.Itoa(p.idx) + "/" + strconv.Itoa(len(p.list))
	if p.msg != "" {
		line += " msg " + strconv.Quote(p.msg)
	}
	if a.paused {
		line += " paused"
	}
	if p.idx >= len(p.list) {
		return line
	}
	s := p.list[p.idx]
	line += " video " + s.v.ID
	if s.err != nil {
		line += " err " + strconv.Quote(s.err.Error())
	}
	sp, ok := s.vp.(*streamPlayer)
	if !ok || sp == nil || sp.live == nil {
		return line + " no player"
	}
	ready, w, h, err := sp.live.ViewState()
	line += " ready " + strconv.FormatBool(ready) + " " + strconv.Itoa(w) + "x" + strconv.Itoa(h) +
		" at " + sp.live.Position().Round(100*time.Millisecond).String() + "/" + sp.live.ViewDuration().Round(time.Second).String()
	if sp.view == nil {
		line += " no view"
	}
	if err != nil {
		line += " playerr " + strconv.Quote(err.Error())
	}
	return line
}
