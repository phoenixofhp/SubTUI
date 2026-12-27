package ui

import (
	"fmt"
	"image"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/MattiaPun/SubTUI/v2/internal/api"
	"github.com/MattiaPun/SubTUI/v2/internal/player"
	"github.com/charmbracelet/x/ansi"
	zone "github.com/lrstanley/bubblezone/v2"
)

// matrixModel builds a fully populated model (long titles, 200 songs,
// 20 playlists, a 50-song queue, 100 lyric lines) and runs it through a
// WindowSizeMsg, as the real program would. LoadConfig loads the real
// default config so column/keybind settings match production.
// Note: zone.NewGlobal is called without a matching Close on purpose:
// bubblezone's Close stops the worker while DefaultManager stays
// non-nil, so a later NewGlobal is a no-op and Scan blocks forever
// once the 200-entry setChan buffer fills up.
func matrixModel(t *testing.T, w, h int, viewMode, displayMode int, readOnly, cover bool) model {
	t.Helper()
	if err := api.LoadConfig(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	// Leave the global cache flags disabled so tests that rely on the
	// zero value (e.g. prefetch) are not affected by the default
	// config loaded here; the view does not use cache settings.
	api.AppConfig.Cache.CoverArt.Enabled = false
	api.AppConfig.Cache.Lyrics.Enabled = false
	api.AppServerConfig.Server.URL = "http://example.com"
	t.Cleanup(func() {
		api.AppServerConfig.Server.URL = ""
		api.AppConfig.Cache.CoverArt.Enabled = false
		api.AppConfig.Cache.Lyrics.Enabled = false
	})
	m := InitialModel(readOnly)
	m.viewMode = viewMode
	m.displayMode = displayMode
	m.readOnly = readOnly
	m.focus = focusMain
	m.playerStatus = player.PlayerStatus{
		Title:   "A Very Long Song Title With Unicode ★ and Accents é",
		Artist:  "Some Artist With A Long Name",
		Album:   "An Album With A Very Long Name Indeed",
		Current: 61, Duration: 240, Volume: 80,
	}
	m.queue = make([]api.Song, 50)
	for i := range m.queue {
		m.queue[i] = api.Song{ID: fmt.Sprintf("q%d", i), Title: fmt.Sprintf("Queue Song %d With Long Title", i), Artist: "Queue Artist", Album: "Queue Album", Duration: 200}
	}
	m.queueIndex = 25
	m.playlists = make([]api.Playlist, 20)
	for i := range m.playlists {
		m.playlists[i] = api.Playlist{ID: fmt.Sprintf("p%d", i), Name: fmt.Sprintf("Playlist %d With A Long Name", i)}
	}
	for i := 0; i < 200; i++ {
		m.songs = append(m.songs, api.Song{
			ID: fmt.Sprintf("s%d", i), Title: fmt.Sprintf("Song %d With A Very Long Title For Wrapping", i),
			Artist: fmt.Sprintf("Artist %d", i), Album: fmt.Sprintf("Album %d", i),
			Year: 1990 + i%30, Genre: "Rock", Rating: i % 6, PlayCount: i,
			Duration: 180 + i%100, TrackNumber: i%12 + 1,
		})
	}
	for i := 0; i < 100; i++ {
		m.albums = append(m.albums, api.Album{ID: fmt.Sprintf("a%d", i), Name: fmt.Sprintf("Album %d With A Long Name", i), Artist: "Album Artist", SongCount: i, Year: 2000 + i%20, Genre: "Rock", Rating: i % 6, Duration: 3000})
	}
	for i := 0; i < 100; i++ {
		m.artists = append(m.artists, api.Artist{ID: fmt.Sprintf("ar%d", i), Name: fmt.Sprintf("Artist %d With A Long Name", i), AlbumCount: i, Rating: i % 6})
	}
	m.cursorMain = 199
	m.mainOffset = 183
	m.cursorSide = 19
	m.sideOffset = 5
	m.songLyrics = []api.StructuredLyrics{{Synced: false, Lines: make([]api.LyricLine, 100)}}
	for i := range m.songLyrics[0].Lines {
		m.songLyrics[0].Lines[i] = api.LyricLine{Start: i * 2000, Value: fmt.Sprintf("Lyric line %d with some longer text here", i)}
	}
	m.songLinesOffset = 90
	if cover {
		m.coverArt = image.NewRGBA(image.Rect(0, 0, 1024, 1024))
	}
	res, _ := m.Update(tea.WindowSizeMsg{Width: w, Height: h})
	return res.(model)
}

func checkViewDims(t *testing.T, label string, content string, w, h int) {
	t.Helper()
	plain := ansi.Strip(content)
	lines := strings.Split(plain, "\n")
	maxW := 0
	for _, ln := range lines {
		if x := lipgloss.Width(ln); x > maxW {
			maxW = x
		}
	}
	// The view must fill the terminal exactly: every rendered screen
	// is built from panes of Width(m.width), Place pads to the size,
	// and cropToSize pads the too-small view, so a narrower maxW
	// would mean a layout regression, not a harmless slack.
	if len(lines) != h || maxW != w {
		t.Errorf("%s %dx%d: lines=%d maxW=%d (want %d lines, maxW=%d)", label, w, h, len(lines), maxW, h, w)
	}
}

func TestViewFillsTerminalAcrossSizesAndModes(t *testing.T) {
	zone.NewGlobal()
	InitStyles()
	sizes := [][2]int{
		{50, 25}, {51, 25}, {55, 26}, {60, 30}, {70, 30}, {80, 25},
		{100, 30}, {120, 40}, {160, 45}, {200, 60}, {300, 100}, {500, 150},
	}
	for _, wh := range sizes {
		for _, display := range []int{displaySongs, displayAlbums, displayArtist} {
			m := matrixModel(t, wh[0], wh[1], viewList, display, false, false)
			checkViewDims(t, fmt.Sprintf("base disp%d", display), m.View().Content, wh[0], wh[1])
		}
		m := matrixModel(t, wh[0], wh[1], viewList, displaySongs, false, false)
		m.showHelp = true
		checkViewDims(t, "help", m.View().Content, wh[0], wh[1])
		m.showHelp = false
		m.showPlaylists = true
		checkViewDims(t, "playlists", m.View().Content, wh[0], wh[1])
		m.showPlaylists = false
		m.showRating = true
		checkViewDims(t, "rating", m.View().Content, wh[0], wh[1])
		m.showRating = false
		m.showMediaPlayer = true
		checkViewDims(t, "media", m.View().Content, wh[0], wh[1])
		m.showHelp = true
		checkViewDims(t, "media+help", m.View().Content, wh[0], wh[1])
		m.showHelp = false
		m.showMediaPlayer = false
		m.viewMode = viewQueue
		checkViewDims(t, "queue", m.View().Content, wh[0], wh[1])
		m.viewMode = viewLogin
		checkViewDims(t, "login", m.View().Content, wh[0], wh[1])
		m = matrixModel(t, wh[0], wh[1], viewList, displaySongs, true, false)
		checkViewDims(t, "readonly", m.View().Content, wh[0], wh[1])
		m = matrixModel(t, wh[0], wh[1], viewList, displaySongs, false, true)
		checkViewDims(t, "cover-mosaic", m.View().Content, wh[0], wh[1])
		m.showMediaPlayer = true
		checkViewDims(t, "media-cover", m.View().Content, wh[0], wh[1])
	}
}

func TestViewSmallTerminals(t *testing.T) {
	zone.NewGlobal()
	InitStyles()
	for _, wh := range [][2]int{{49, 24}, {50, 24}, {49, 25}, {30, 20}, {10, 5}, {1, 1}} {
		m := matrixModel(t, wh[0], wh[1], viewList, displaySongs, false, false)
		checkViewDims(t, fmt.Sprintf("small %dx%d", wh[0], wh[1]), m.View().Content, wh[0], wh[1])
	}
	// A zero-size window must not panic; Bubble Tea's plausibility
	// check keeps such sizes away from the renderer in practice.
	m := matrixModel(t, 0, 0, viewList, displaySongs, false, false)
	_ = m.View()
}

func TestNativeCoverArtFillsTerminal(t *testing.T) {
	zone.NewGlobal()
	InitStyles()
	m := matrixModel(t, 120, 40, viewList, displaySongs, false, true)
	m.imageSupport = tea.ImageSupportMsg{Protocol: tea.ImageProtocolKitty, CellWidth: 10, CellHeight: 20}
	m.imageSupportKnown = true
	m.playerStatus = player.PlayerStatus{Title: "Song", Artist: "Artist", Album: "Album", Current: 1, Duration: 200, Volume: 100}
	v := m.View()
	if len(v.Images) == 0 {
		t.Fatal("expected native footer image")
	}
	checkViewDims(t, "native base", v.Content, 120, 40)
	m.showMediaPlayer = true
	if v = m.View(); len(v.Images) == 0 {
		t.Fatal("expected native media image")
	}
	checkViewDims(t, "native media", v.Content, 120, 40)
	// HalfBlocks falls back to mosaic, and overlays carry no images.
	m.imageSupport.Protocol = tea.ImageProtocolHalfBlocks
	m.showHelp = true
	if v = m.View(); len(v.Images) != 0 {
		t.Fatal("help overlay should not carry images")
	}
}

func TestResizeSequenceStaysInBounds(t *testing.T) {
	zone.NewGlobal()
	InitStyles()
	m := matrixModel(t, 300, 100, viewList, displaySongs, false, false)
	for _, wh := range [][2]int{{50, 25}, {80, 25}, {500, 150}, {60, 30}, {50, 25}, {300, 100}} {
		res, _ := m.Update(tea.WindowSizeMsg{Width: wh[0], Height: wh[1]})
		m = res.(model)
		checkViewDims(t, fmt.Sprintf("seq %dx%d", wh[0], wh[1]), m.View().Content, wh[0], wh[1])
	}
	if m.cursorMain < m.mainOffset || m.cursorMain >= m.mainOffset+_getMainVisibleRows(m) {
		t.Fatalf("cursor %d not in offset %d (%d rows)", m.cursorMain, m.mainOffset, _getMainVisibleRows(m))
	}
	if !strings.Contains(ansi.Strip(m.View().Content), "> ") {
		t.Fatal("cursor not visible after resize sequence")
	}
}

func TestViewEdgeStates(t *testing.T) {
	zone.NewGlobal()
	InitStyles()
	for _, wh := range [][2]int{{50, 25}, {80, 25}, {200, 60}} {
		if err := api.LoadConfig(t.TempDir()); err != nil {
			t.Fatal(err)
		}
		m := InitialModel(false)
		m.viewMode = viewList
		m.loading = true
		res, _ := m.Update(tea.WindowSizeMsg{Width: wh[0], Height: wh[1]})
		m = res.(model)
		if got := lipgloss.Height(ansi.Strip(m.View().Content)); got != wh[1] {
			t.Errorf("empty+loading %dx%d height=%d", wh[0], wh[1], got)
		}
		m.loading = false
		m.showMediaPlayer = true
		m.queue = nil
		if got := lipgloss.Height(ansi.Strip(m.View().Content)); got != wh[1] {
			t.Errorf("empty media %dx%d height=%d", wh[0], wh[1], got)
		}
	}
	// Filter modes widen the header by one column.
	for _, f := range []int{filterSongs, filterAlbums, filterArtist} {
		m := matrixModel(t, 50, 25, viewList, displaySongs, false, false)
		m.filterMode = f
		if got := lipgloss.Height(ansi.Strip(m.View().Content)); got != 25 {
			t.Errorf("filter %d height=%d", f, got)
		}
	}
	// A full-length search value must not wrap the header.
	m := matrixModel(t, 50, 25, viewList, displaySongs, false, false)
	m.textInput.SetValue(strings.Repeat("x", 156))
	if got := lipgloss.Height(ansi.Strip(m.View().Content)); got != 25 {
		t.Errorf("long text height=%d", got)
	}
}
