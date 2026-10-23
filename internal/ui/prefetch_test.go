package ui

import (
	"testing"

	"github.com/MattiaPun/SubTUI/v2/internal/api"
	"github.com/MattiaPun/SubTUI/v2/internal/player"
)

func queueModel(loopMode int) model {
	return model{
		queue: []api.Song{
			{ID: "A", Title: "Song A"},
			{ID: "B", Title: "Song B"},
			{ID: "C", Title: "Song C"},
		},
		queueIndex: 0,
		loopMode:   loopMode,
	}
}

func TestNextSong(t *testing.T) {
	tests := []struct {
		name   string
		model  model
		wantID string
		wantOk bool
	}{
		{"middle of the queue", queueModel(LoopNone), "B", true},
		{"last with loop all", func() model { m := queueModel(LoopAll); m.queueIndex = 2; return m }(), "A", true},
		{"last without loop", func() model { m := queueModel(LoopNone); m.queueIndex = 2; return m }(), "", false},
		{"single track", model{queue: []api.Song{{ID: "A"}}, queueIndex: 0}, "", false},
		{"loop one", func() model { m := queueModel(LoopOne); return m }(), "", false},
		{"empty queue", model{}, "", false},
		{"index out of range", model{queue: []api.Song{{ID: "A"}}, queueIndex: 4}, "", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := tc.model.nextSong()
			if ok != tc.wantOk {
				t.Fatalf("ok = %v, want %v", ok, tc.wantOk)
			}
			if got.ID != tc.wantID {
				t.Fatalf("id = %q, want %q", got.ID, tc.wantID)
			}
		})
	}
}

func TestPrefetchedLyricsAreStoredAndTaken(t *testing.T) {
	var m model

	lyrics := []api.StructuredLyrics{{Lines: []api.LyricLine{{Value: "hello"}}}}
	m.storePrefetchedLyrics("B", lyrics)

	got, ok := m.takePrefetchedLyrics("B")
	if !ok {
		t.Fatal("prefetched lyrics were not found")
	}
	if len(got) != 1 || got[0].Lines[0].Value != "hello" {
		t.Fatalf("unexpected lyrics: %v", got)
	}

	if _, ok := m.takePrefetchedLyrics("B"); ok {
		t.Fatal("lyrics were returned twice")
	}
}

func TestPrefetchedLyricsAreBounded(t *testing.T) {
	var m model

	for i := 0; i < maxPrefetchedLyrics+3; i++ {
		m.storePrefetchedLyrics(string(rune('a'+i)), nil)
	}

	if len(m.prefetchedLyrics) != maxPrefetchedLyrics {
		t.Fatalf("stored %d entries, want %d", len(m.prefetchedLyrics), maxPrefetchedLyrics)
	}
	if len(m.prefetchOrder) != maxPrefetchedLyrics {
		t.Fatalf("order holds %d entries, want %d", len(m.prefetchOrder), maxPrefetchedLyrics)
	}

	// The oldest entries were dropped.
	if _, ok := m.takePrefetchedLyrics("a"); ok {
		t.Fatal("oldest entry was not evicted")
	}
	if _, ok := m.takePrefetchedLyrics(string(rune('a' + maxPrefetchedLyrics + 2))); !ok {
		t.Fatal("newest entry was evicted")
	}
}

func TestSongChangeUsesPrefetchedLyrics(t *testing.T) {
	m := queueModel(LoopNone)
	m.lastPlayedSongPath = "stream?id=A"
	m.playerStatus = player.PlayerStatus{Path: "stream?id=A"}
	m.lyricsSongID = "A"
	m.songLyrics = lyricsWith("song A lyrics")

	prefetched := lyricsWith("song B lyrics")
	m.storePrefetchedLyrics("B", prefetched)

	next, _ := m.handleStatus(statusMsg(player.PlayerStatus{Path: "stream?id=B"}))
	updated := next.(model)

	if updated.queueIndex != 1 {
		t.Fatalf("queue index = %d, want 1", updated.queueIndex)
	}
	if updated.lyricsLoading {
		t.Fatal("prefetched lyrics still put the pane into the loading state")
	}
	if updated.lyricsSongID != "B" {
		t.Fatalf("lyrics song id = %q, want B", updated.lyricsSongID)
	}
	if len(updated.songLyrics) != 1 || updated.songLyrics[0].Lines[0].Value != "song B lyrics" {
		t.Fatalf("prefetched lyrics were not shown: %v", updated.songLyrics)
	}
	if _, ok := updated.takePrefetchedLyrics("B"); ok {
		t.Fatal("prefetched lyrics were not consumed")
	}
}

func TestSongChangeWithoutPrefetchLoadsLyrics(t *testing.T) {
	m := queueModel(LoopNone)
	m.lastPlayedSongPath = "stream?id=A"
	m.lyricsSongID = "A"

	next, cmd := m.handleStatus(statusMsg(player.PlayerStatus{Path: "stream?id=B"}))
	updated := next.(model)

	if cmd == nil {
		t.Fatal("no command was scheduled")
	}
	if !updated.lyricsLoading {
		t.Fatal("lyrics are not marked as loading")
	}
	if updated.songLyrics != nil {
		t.Fatalf("lyrics of the previous song were kept: %v", updated.songLyrics)
	}
}

func TestStalePrefetchForCurrentSongIsIgnored(t *testing.T) {
	m := queueModel(LoopNone)
	m.lyricsSongID = "B"
	m.songLyrics = lyricsWith("current")
	m.lyricsLoading = false

	next, _ := m.handleLyricsPrefetched(lyricsPrefetchedMsg{id: "B", result: lyricsWith("stale")})
	updated := next.(model)

	if len(updated.songLyrics) != 1 || updated.songLyrics[0].Lines[0].Value != "current" {
		t.Fatalf("prefetch overwrote the visible lyrics: %v", updated.songLyrics)
	}
	if len(updated.prefetchedLyrics) != 0 {
		t.Fatal("stale prefetch was stored")
	}
}

func TestQueueEndClearsPrefetch(t *testing.T) {
	m := queueModel(LoopNone)
	m.storePrefetchedLyrics("B", lyricsWith("b"))

	next, _ := m.handleStatus(statusMsg(player.PlayerStatus{}))
	updated := next.(model)

	if updated.prefetchedLyrics != nil || updated.prefetchOrder != nil {
		t.Fatal("prefetched lyrics survived the end of the queue")
	}
}
