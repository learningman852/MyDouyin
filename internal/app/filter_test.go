package app

import (
	"testing"
	"time"

	"douyin/internal/dy"
)

func TestVideoFilterBlocks(t *testing.T) {
	v := dy.Video{Desc: "今天的电影解说 #剧情", Author: "小明", AuthorUID: "42", Likes: 800, Duration: 30 * time.Second}
	cases := []struct {
		name string
		f    videoFilter
		want bool
	}{
		{"none", videoFilter{}, false},
		{"word", videoFilter{Words: []string{"解说"}}, true},
		{"topic", videoFilter{Words: []string{"#剧情"}}, true},
		{"author name", videoFilter{Authors: []string{"小明"}}, true},
		{"author uid", videoFilter{Authors: []string{"42"}}, true},
		{"likes below", videoFilter{MinLikes: 1000}, true},
		{"likes enough", videoFilter{MinLikes: 500}, false},
		{"too short", videoFilter{MinSec: 60}, true},
		{"too long", videoFilter{MaxMin: 1}, false},
		{"mix off", videoFilter{Mix: true}, false},
		{"ads off", videoFilter{Ads: true}, false},
	}
	for _, c := range cases {
		if got := c.f.blocks(v); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
	if !(videoFilter{Ads: true}).blocks(dy.Video{Ad: true}) {
		t.Error("ad not blocked")
	}
	if !(videoFilter{Mix: true}).blocks(dy.Video{Mix: dy.Mix{ID: "1"}}) {
		t.Error("mix not blocked")
	}
	if (videoFilter{MinLikes: 10}).blocks(dy.Video{Live: &dy.Live{}}) {
		t.Error("live room blocked by likes")
	}
}

func TestParseCount(t *testing.T) {
	for in, want := range map[string]int{"": 0, "5000": 5000, "1万": 10000, "1.5w": 15000, "3k": 3000, "abc": 0, "1,200": 1200} {
		if got := parseCount(in); got != want {
			t.Errorf("parseCount(%q) = %d, want %d", in, got, want)
		}
	}
}
