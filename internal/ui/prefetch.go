package ui

import (
	"github.com/MattiaPun/SubTUI/v2/internal/api"
	tea "github.com/charmbracelet/bubbletea"
)

// maxPrefetchedLyrics bounds the lyrics kept for upcoming tracks. Only the next
// track is prefetched, so a handful of entries is plenty even when the user
// skips through the queue quickly.
const maxPrefetchedLyrics = 8

// nextSong returns the track that will play after the current one.
func (m model) nextSong() (api.Song, bool) {
	if len(m.queue) == 0 || m.queueIndex < 0 || m.queueIndex >= len(m.queue) {
		return api.Song{}, false
	}

	// Repeating the same track does not need a new prefetch.
	if m.loopMode == LoopOne {
		return api.Song{}, false
	}

	next := m.queueIndex + 1
	if next >= len(m.queue) {
		if m.loopMode != LoopAll {
			return api.Song{}, false
		}
		next = 0
	}

	if next == m.queueIndex {
		return api.Song{}, false
	}

	return m.queue[next], true
}

// prefetchNextTrackCmd warms the artwork and lyrics caches for the track that
// comes next, so switching to it does not wait for the network.
func (m model) prefetchNextTrackCmd() tea.Cmd {
	next, ok := m.nextSong()
	if !ok {
		return nil
	}

	var cmds []tea.Cmd

	// Without the cover art cache a prefetched image would be downloaded and
	// thrown away immediately.
	if api.AppConfig.Theme.DisplayAlbumArt && api.AppConfig.Cache.CoverArt.Enabled {
		cmds = append(cmds, prefetchCoverArtCmd(next.CoverArtID()))
	}

	cmds = append(cmds, prefetchLyricsCmd(next.ID))

	return tea.Batch(cmds...)
}

// storePrefetchedLyrics keeps lyrics for a track that is not playing yet.
func (m *model) storePrefetchedLyrics(id string, lyrics []api.StructuredLyrics) {
	if id == "" {
		return
	}

	if m.prefetchedLyrics == nil {
		m.prefetchedLyrics = make(map[string][]api.StructuredLyrics)
	}

	if _, exists := m.prefetchedLyrics[id]; !exists {
		m.prefetchOrder = append(m.prefetchOrder, id)
	}
	m.prefetchedLyrics[id] = lyrics

	for len(m.prefetchOrder) > maxPrefetchedLyrics {
		oldest := m.prefetchOrder[0]
		m.prefetchOrder = m.prefetchOrder[1:]
		delete(m.prefetchedLyrics, oldest)
	}
}

// takePrefetchedLyrics returns and forgets the prefetched lyrics for a track.
func (m *model) takePrefetchedLyrics(id string) ([]api.StructuredLyrics, bool) {
	lyrics, ok := m.prefetchedLyrics[id]
	if !ok {
		return nil, false
	}

	delete(m.prefetchedLyrics, id)

	for i, candidate := range m.prefetchOrder {
		if candidate == id {
			m.prefetchOrder = append(m.prefetchOrder[:i], m.prefetchOrder[i+1:]...)
			break
		}
	}

	return lyrics, true
}
