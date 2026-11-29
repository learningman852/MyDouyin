package app

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// TikTok's web For You is told nothing of what plays here, so it hands back
// videos already watched, again and again (2026-11-29). What played on it is
// kept, the newest ttSeenMax, across runs, and left out when it comes back.
//
// Douyin's 推荐, 精选 and 引力场 too (2026-11-29): it is told only while
// logged in, in batches, and 引力场 reopens on the last run's cached ring.
const ttSeenMax = 5000

// seenFeed is whether p is a recommend feed that leaves out what was seen.
func (a *app) seenFeed(p *page) bool {
	return a.recommends(p)
}

func (a *app) ttSeenFile() string {
	if a.settingsFile == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(a.settingsFile), "tt-seen.json")
}

// loadTTSeen reads what earlier runs saw on For You.
func (a *app) loadTTSeen() {
	a.ttSeen = map[string]bool{}
	f := a.ttSeenFile()
	if f == "" {
		return
	}
	b, err := os.ReadFile(f)
	if err != nil {
		return
	}
	var ids []string
	if json.Unmarshal(b, &ids) != nil {
		return
	}
	for _, id := range ids {
		if !a.ttSeen[id] {
			a.ttSeen[id] = true
			a.ttSeenList = append(a.ttSeenList, id)
		}
	}
}

// markTTSeen notes that id played on For You; written every so often and
// as the window closes.
func (a *app) markTTSeen(id string) {
	if id == "" || a.ttSeen == nil || a.ttSeen[id] {
		return
	}
	a.ttSeen[id] = true
	a.ttSeenList = append(a.ttSeenList, id)
	if n := len(a.ttSeenList) - ttSeenMax; n > 0 {
		for _, old := range a.ttSeenList[:n] {
			delete(a.ttSeen, old)
		}
		a.ttSeenList = append([]string(nil), a.ttSeenList[n:]...)
	}
	a.ttSeenDirty++
	if a.ttSeenDirty >= 10 {
		a.keepTTSeen()
	}
}

// keepTTSeen writes what was seen on For You.
func (a *app) keepTTSeen() {
	f := a.ttSeenFile()
	if f == "" || a.ttSeenDirty == 0 {
		return
	}
	b, _ := json.Marshal(a.ttSeenList)
	if os.WriteFile(f, b, 0o600) == nil {
		a.ttSeenDirty = 0
	}
}
