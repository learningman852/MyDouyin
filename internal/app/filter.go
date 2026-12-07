package app

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"douyin/internal/dy"
	"github.com/egoist/mygo/ui"
)

// videoFilter is what the 过滤 page of the settings keeps out of the
// recommendations (推荐, 精选 and 引力场's covers): videos with a blocked word
// in their text or topics, by a blocked author, with fewer likes than asked,
// shorter or longer than asked, ads, and episodes of a series (合集, 短剧).
// The pages of an author, of 关注 and of a search show everything.
type videoFilter struct {
	Words    []string `json:"words,omitempty"`    // in the text, its #topics included, or the author's name
	Authors  []string `json:"authors,omitempty"`  // a nickname or numeric uid, matched whole
	MinLikes int      `json:"minLikes,omitempty"` // fewer likes than this: out; 0 for no limit
	MinSec   int      `json:"minSec,omitempty"`   // shorter than this many seconds: out
	MaxMin   int      `json:"maxMin,omitempty"`   // longer than this many minutes: out
	Ads      bool     `json:"ads,omitempty"`
	Mix      bool     `json:"mix,omitempty"`
}

func (f videoFilter) equal(o videoFilter) bool {
	return slices.Equal(f.Words, o.Words) && slices.Equal(f.Authors, o.Authors) &&
		f.MinLikes == o.MinLikes && f.MinSec == o.MinSec && f.MaxMin == o.MaxMin &&
		f.Ads == o.Ads && f.Mix == o.Mix
}

// blocks reports whether v stays out of a recommendation list. A live room
// has no counts or length, so only its words and author apply to it.
func (f videoFilter) blocks(v dy.Video) bool {
	if f.Ads && v.Ad {
		return true
	}
	if len(f.Authors) > 0 {
		for _, au := range f.Authors {
			if strings.EqualFold(au, v.Author) || au == v.AuthorUID {
				return true
			}
		}
	}
	if len(f.Words) > 0 {
		text := strings.ToLower(v.Desc + "\n" + v.Author + "\n" + v.Mix.Name)
		for _, w := range f.Words {
			if strings.Contains(text, strings.ToLower(w)) {
				return true
			}
		}
	}
	if v.Live != nil {
		return false
	}
	if f.Mix && v.Mix.ID != "" {
		return true
	}
	if f.MinLikes > 0 && v.Likes < f.MinLikes {
		return true
	}
	if v.Duration > 0 {
		if f.MinSec > 0 && v.Duration < time.Duration(f.MinSec)*time.Second {
			return true
		}
		if f.MaxMin > 0 && v.Duration > time.Duration(f.MaxMin)*time.Minute {
			return true
		}
	}
	return false
}

// recommends is whether p is one of the recommendation lists the filters
// and 推荐不看直播 apply to, TikTok's For You among them.
func (a *app) recommends(p *page) bool {
	return p != nil && (p == a.feed || p == a.picks || p == a.orbitPicks || p == a.ttFeed)
}

// recommendsShown is whether the page shown plays a recommendation list.
func (a *app) recommendsShown() bool {
	p := a.cur()
	if p != nil && p.from != nil {
		p = p.from
	}
	return a.recommends(p)
}

// skips is whether v stays out of p: a live room with 跳过直播 on, or
// what the filters block, in a recommendation list.
func (a *app) skips(p *page, v dy.Video) bool {
	if a.skipsUpstream(p, v) {
		return true
	}
	if !a.recommends(p) {
		return false
	}
	return a.skipsLive(p) && v.Live != nil || a.filterFor(p).blocks(v) || a.seenFeed(p) && v.ID != "" && a.ttSeen[v.ID]
}

// ttStartWords are the words TikTok's filter starts with: Chinese politics
// and history stay out of For You. They can be removed like any other.
var ttStartWords = []string{
	"ccp", "chinese history", "china history", "chinese politics", "china politics",
	"xi jinping", "xijinping", "mao zedong", "maozedong", "communist", "tiananmen",
	"cultural revolution", "qing dynasty", "ming dynasty", "taiwan", "hong kong protest",
	"uyghur", "geopolitic",
	"政治", "历史", "共产党", "习近平", "毛泽东", "六四", "文革", "中共", "台湾", "香港",
}

// filterFor is the filter p's list keeps to: TikTok's For You has its own.
func (a *app) filterFor(p *page) *videoFilter {
	if p != nil && p == a.ttFeed {
		return &a.ttFilter
	}
	return &a.filter
}

// liveFilter is the filter of the mode on screen, which the 过滤 page and
// 不看这个作者 change.
func (a *app) liveFilter() *videoFilter {
	if a.isTikTok() {
		return &a.ttFilter
	}
	return &a.filter
}

// pruneFiltered takes what the filters now block out of the recommendation
// lists loaded, as a setting changes.
func (a *app) pruneFiltered() {
	for _, p := range []*page{a.feed, a.picks, a.orbitPicks, a.ttFeed} {
		a.dropSkipped(p)
	}
}

// dropSkipped takes what skips out of p, keeping the video playing now so
// nothing under the dialog jumps.
func (a *app) dropSkipped(p *page) {
	if p == nil || len(p.list) == 0 {
		return
	}
	for _, o := range a.pages { // a page playing p's list copies it by position: leave p as it is
		if o.from == p {
			return
		}
	}
	cur := -1
	if p.playing || !p.grid {
		cur = p.idx
	}
	kept := make([]*slot, 0, len(p.list))
	idx := 0
	for i, s := range p.list {
		if i != cur && a.skips(p, s.v) {
			a.release(s)
			continue
		}
		if i == p.idx {
			idx = len(kept)
		}
		kept = append(kept, s)
	}
	if len(kept) == len(p.list) {
		return
	}
	p.list, p.idx = kept, min(idx, max(0, len(kept)-1))
	p.done = false
}

// cleanWords keeps words, trimmed, once each, in a new slice.
func cleanWords(words []string) []string {
	var out []string
	for _, w := range words {
		w = strings.TrimSpace(w)
		if w != "" && !slices.ContainsFunc(out, func(o string) bool { return strings.EqualFold(o, w) }) {
			out = append(out, w)
		}
	}
	return out
}

// parseCount reads a count as people write it: 5000, 1.5万, 2w, 3k, 1亿.
// It returns 0 for an empty or unreadable one, which is no limit.
func parseCount(s string) int {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, ",", "")
	mult := 1.0
	for _, u := range []struct {
		suffix string
		m      float64
	}{{"亿", 1e8}, {"万", 1e4}, {"w", 1e4}, {"k", 1e3}, {"千", 1e3}} {
		if strings.HasSuffix(s, u.suffix) {
			s, mult = strings.TrimSuffix(s, u.suffix), u.m
			break
		}
	}
	f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || f <= 0 {
		return 0
	}
	return int(f * mult)
}

// countText writes n back for its field: "" for none.
func filterCountText(n int) string {
	switch {
	case n <= 0:
		return ""
	case n%10000 == 0:
		return strconv.Itoa(n/10000) + "万"
	}
	return strconv.Itoa(n)
}

func intText(n int) string {
	if n <= 0 {
		return ""
	}
	return strconv.Itoa(n)
}

// filterState is the 过滤 page's fields as they are being written.
type filterState struct {
	wordText, authorText              string
	likesText, minSecText, maxMinText string
	wordBox, authorBox                ui.Handle
	likesBox, minSecBox, maxMinBox    ui.Handle
	loaded                            bool // the number fields were filled from the settings
	tt                                bool // ...from TikTok's filter
}

// filterInputFocused is whether one of the 过滤 page's fields has the focus,
// which keeps the player's shortcuts off while typing.
func (a *app) filterInputFocused(c *ui.Context) bool {
	fs := &a.filterUI
	return c.Focused(fs.wordBox) || c.Focused(fs.authorBox) || c.Focused(fs.likesBox) || c.Focused(fs.minSecBox) || c.Focused(fs.maxMinBox)
}

// blockAuthor adds v's author to the blocked ones, from the 更多 menu, and
// moves on from the video.
func (a *app) blockAuthor(v dy.Video) {
	if v.Author == "" {
		return
	}
	f := a.liveFilter()
	f.Authors = cleanWords(append(slices.Clone(f.Authors), v.Author))
	a.toast = "以后推荐里不再出现 @" + v.Author + "，可在 设置 → 过滤 里撤销"
	a.step(1)
	a.post(a.pruneFiltered)
}

// filterSettings is the 过滤 page: what the recommendations leave out.
func (a *app) filterSettings(c *ui.Context, group func(string, func()), row func(string, string, func())) {
	fs := &a.filterUI
	tt := a.isTikTok()
	f := a.liveFilter()
	if !fs.loaded || fs.tt != tt {
		fs.likesText, fs.minSecText, fs.maxMinText = filterCountText(f.MinLikes), intText(f.MinSec), intText(f.MaxMin)
		fs.wordText, fs.authorText = "", ""
		fs.loaded, fs.tt = true, tt
	}
	before := *f
	before.Words, before.Authors = slices.Clone(f.Words), slices.Clone(f.Authors)
	input := func(key string, box *ui.Handle, text *string, width float32, placeholder, label string) ui.Element {
		var in ui.Element
		ui.Row(c.Key(key+"-wrap")).Width(width).Height(32).PaddingX(10).Radius(8).AlignItems(ui.Center).
			Background(pal.searchTint).Border(1, onOff(c.Focused(*box), pal.focusBorder, pal.searchBorder)).Children(func() {
			in = ui.TextInputBase(c.Key(key), text).Bind(box).Grow(1).Placeholder(placeholder).FontSize(12.5).Label(label)
		})
		return in
	}
	chips := func(key string, words []string, set func([]string)) {
		if len(words) == 0 {
			return
		}
		ui.Row(c.Key(key+"-list")).Wrap().Gap(6).Padding(0, 16, 14, 16).Children(func() {
			for i, w := range words {
				b := ui.ButtonBase(c.Key(key+":"+w)).Row().Height(26).PaddingX(10).Gap(5).Radius(13).AlignItems(ui.Center).
					FocusRing(false).Label("移除 "+w).Border(1, pal.hairline)
				b.Background(onOff(b.Hovered() || b.FocusVisible(), pal.press, pal.pillBg))
				b.Children(func() {
					ui.Text(c, w).FontSize(12.5).TextColor(pal.text).SingleLine()
					ui.Icon(c, iconClose).Size(10, 10).TextColor(pal.muted)
				})
				if b.Clicked() {
					set(slices.Delete(slices.Clone(words), i, i+1))
				}
			}
		})
	}
	if tt {
		ui.Text(c, "这是 TikTok 的过滤，只作用于 For You，和抖音的分开；切回抖音再打开这里改抖音的。关注、搜索、作者主页照常显示全部。").FontSize(12).TextColor(pal.faint).Margin(0, 4, 4, 4)
	} else {
		ui.Text(c, "这是抖音的过滤，只作用于推荐、精选和引力场，和 TikTok 的分开。关注、搜索、作者主页照常显示全部。").FontSize(12).TextColor(pal.faint).Margin(0, 4, 4, 4)
	}
	group("类型", func() {
		row("不看直播", "推荐、关注等视频流都跳过直播间（「直播」页不受影响），和「播放」里的「跳过直播」是同一个开关", func() {
			on := a.skipLive
			if ui.Switch(c.Key("hideLive"), &on).Label("不看直播开关").Changed() {
				a.setSkipLive(on)
			}
		})
		row("不看广告", onOff(tt, "跳过 TikTok 标了广告的视频", "跳过抖音标了广告的视频"), func() {
			ui.Switch(c.Key("filterAds"), &f.Ads).Label("不看广告开关")
		})
		if !tt { // TikTok's list says nothing of a series
			row("不看合集和短剧", "跳过属于合集、短剧系列的视频", func() {
				ui.Switch(c.Key("filterMix"), &f.Mix).Label("不看合集和短剧开关")
			})
		}
	})
	group("数量与时长", func() {
		row("点赞少于", "低于这个点赞数的不看，可写 5000、1万、2w，留空不限", func() {
			if input("filterLikes", &fs.likesBox, &fs.likesText, 110, "不限", "最少点赞数").Changed() {
				f.MinLikes = parseCount(fs.likesText)
			}
		})
		row("短于（秒）", "比这更短的视频不看，留空不限", func() {
			if input("filterMinSec", &fs.minSecBox, &fs.minSecText, 110, "不限", "最短秒数").Changed() {
				f.MinSec = parseCount(fs.minSecText)
			}
		})
		row("长于（分钟）", "比这更长的视频不看，留空不限", func() {
			if input("filterMaxMin", &fs.maxMinBox, &fs.maxMinText, 110, "不限", "最长分钟数").Changed() {
				f.MaxMin = parseCount(fs.maxMinText)
			}
		})
	})
	group("关键词与作者", func() {
		row("屏蔽关键词", "文案、#话题、作者名、合集名里有就不看", func() {
			if in := input("filterWord", &fs.wordBox, &fs.wordText, 230, "输入词，回车添加", "添加屏蔽关键词"); in.Submitted() && strings.TrimSpace(fs.wordText) != "" {
				f.Words = cleanWords(append(slices.Clone(f.Words), fs.wordText))
				fs.wordText = ""
			}
		})
		chips("filterWords", f.Words, func(w []string) { f.Words = cleanWords(w) })
		row("屏蔽作者", "填昵称或 uid；视频右侧「更多」里也能一键不看", func() {
			if in := input("filterAuthor", &fs.authorBox, &fs.authorText, 230, "输入昵称，回车添加", "添加屏蔽作者"); in.Submitted() && strings.TrimSpace(fs.authorText) != "" {
				f.Authors = cleanWords(append(slices.Clone(f.Authors), strings.TrimPrefix(strings.TrimSpace(fs.authorText), "@")))
				fs.authorText = ""
			}
		})
		chips("filterAuthors", f.Authors, func(w []string) { f.Authors = cleanWords(w) })
	})
	if !f.equal(before) {
		a.pruneFiltered()
	}
}
