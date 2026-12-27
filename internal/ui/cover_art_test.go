package ui

import (
	"image"
	"image/color"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/MattiaPun/SubTUI/v2/internal/api"
	"github.com/charmbracelet/x/ansi"
	"github.com/mattn/go-runewidth"
)

func solidImage(w, h int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{255, 255, 255, 255})
		}
	}
	return img
}

func TestCoverArtCellSize(t *testing.T) {
	square := solidImage(500, 500)
	wide := solidImage(600, 300)
	tall := solidImage(300, 600)

	tests := []struct {
		name         string
		img          image.Image
		maxW, maxH   int
		cellW, cellH int
		wantW, wantH int
	}{
		{"square fits width", square, 10, 20, 10, 20, 10, 5},
		{"square clipped by height", square, 60, 17, 10, 20, 34, 17},
		{"wide fits width", wide, 60, 20, 10, 20, 60, 15},
		{"tall clipped by height", tall, 60, 20, 10, 20, 20, 20},
		{"tiny box", square, 1, 1, 10, 20, 1, 1},
		// Taller cells (2.5:1) must shrink the box, not assume 2:1.
		{"square with tall cells", square, 10, 20, 10, 25, 10, 4},
		{"square clipped by tall cells", square, 62, 17, 12, 30, 43, 17},
		// Only the cell aspect ratio matters, not its absolute size.
		{"wide with smaller 2:1 cells", wide, 60, 20, 8, 16, 60, 15},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w, h := coverArtCellSize(tc.img, tc.maxW, tc.maxH, tc.cellW, tc.cellH)
			if w != tc.wantW || h != tc.wantH {
				t.Fatalf("got %dx%d, want %dx%d", w, h, tc.wantW, tc.wantH)
			}
		})
	}
}

// Largest contiguous run of full blocks in a line (art is rendered as solid
// white blocks for the test image).
func blockRun(line string) int {
	best, cur := 0, 0
	for _, r := range line {
		if r == '█' {
			cur++
			if cur > best {
				best = cur
			}
		} else {
			cur = 0
		}
	}
	return best
}

func TestUseNativeCoverArt(t *testing.T) {
	m := model{coverArt: solidImage(500, 500)}
	if m.useNativeCoverArt() {
		t.Fatal("expected fallback before ImageSupportMsg arrives")
	}
	m.imageSupportKnown = true
	m.imageSupport.Protocol = tea.ImageProtocolHalfBlocks
	if m.useNativeCoverArt() {
		t.Fatal("expected mosaic fallback for half-block terminals")
	}
	m.imageSupport.Protocol = tea.ImageProtocolKitty
	if !m.useNativeCoverArt() {
		t.Fatal("expected native rendering for Kitty terminals")
	}
	m.imageSupport.Protocol = tea.ImageProtocolSixel
	if !m.useNativeCoverArt() {
		t.Fatal("expected native rendering for Sixel terminals")
	}
	m.imageSupport.Protocol = tea.ImageProtocolITerm2
	if !m.useNativeCoverArt() {
		t.Fatal("expected native rendering for iTerm2 terminals")
	}
	// An unresolved Auto protocol must not trigger native rendering:
	// Bubble Tea resolves it before sending ImageSupportMsg, but the
	// whitelist must not rely on that invariant.
	m.imageSupport.Protocol = tea.ImageProtocolAuto
	if m.useNativeCoverArt() {
		t.Fatal("expected mosaic fallback for Auto protocol")
	}
}

func TestUseNativeCoverArtMosaicConfig(t *testing.T) {
	m := model{
		coverArt:          solidImage(500, 500),
		imageSupportKnown: true,
		imageSupport:      tea.ImageSupportMsg{Protocol: tea.ImageProtocolKitty},
	}
	api.AppConfig.Theme.MosaicCoverArt = true
	t.Cleanup(func() { api.AppConfig.Theme.MosaicCoverArt = false })

	if m.useNativeCoverArt() {
		t.Fatal("expected mosaic rendering when mosaic_cover_art is enabled")
	}
	// With the option off, the same Kitty setup uses native rendering.
	api.AppConfig.Theme.MosaicCoverArt = false
	if !m.useNativeCoverArt() {
		t.Fatal("expected native rendering when mosaic_cover_art is disabled")
	}
}

func TestCoverArtFillsMediaPlayerPane(t *testing.T) {
	InitStyles()

	m := model{
		width:           160,
		height:          45,
		showMediaPlayer: true,
		coverArt:        solidImage(500, 500),
		queue:           []api.Song{{Title: "Song", Artist: "Artist", Album: "Album"}},
		queueIndex:      0,
	}

	// Half-block terminals use the mosaic fallback.
	m.imageSupportKnown = true
	m.imageSupport.Protocol = tea.ImageProtocolHalfBlocks

	contentStr, images := mediaPlayerContent(m)
	if len(images) != 0 {
		t.Fatalf("expected no native images in fallback mode, got %d", len(images))
	}
	content := ansi.Strip(contentStr)
	lines := strings.Split(content, "\n")

	runs, rows := 0, 0
	for _, line := range lines {
		if run := blockRun(line); run > 0 {
			rows++
			if run > runs {
				runs = run
			}
		}
	}

	// availableWidth=156 -> side width=62; height=42 -> cover box content 17 rows
	wantW, wantH := coverArtCellSize(m.coverArt, 62, 17, 10, 20)
	if runs != wantW || rows != wantH {
		t.Fatalf("art block is %dx%d, want %dx%d", runs, rows, wantW, wantH)
	}
	if wantW < 30 || wantH < 15 {
		t.Fatalf("art did not grow to fill the pane: %dx%d", wantW, wantH)
	}

	// The whole media player must not overflow the terminal height.
	if got := len(lines); got > m.height {
		t.Fatalf("media player rendered %d lines, terminal has %d", got, m.height)
	}
	for _, line := range lines {
		if w := runewidth.StringWidth(line); w > m.width {
			t.Fatalf("line wider than terminal: %d > %d (%q)", w, m.width, line)
		}
	}
}

func TestCoverArtNativeMediaPlayerPane(t *testing.T) {
	InitStyles()

	m := model{
		width:             160,
		height:            45,
		showMediaPlayer:   true,
		coverArt:          solidImage(500, 500),
		queue:             []api.Song{{Title: "Song", Artist: "Artist", Album: "Album"}},
		queueIndex:        0,
		imageSupportKnown: true,
		imageSupport:      tea.ImageSupportMsg{Protocol: tea.ImageProtocolKitty},
	}

	contentStr, images := mediaPlayerContent(m)
	if len(images) != 1 {
		t.Fatalf("expected one native image, got %d", len(images))
	}
	img := images[0]
	// The native image takes the whole side pane (62x17 cells); Bubble Tea
	// fits the picture inside it with the real cell size.
	if img.Width != 62 || img.Height != 17 {
		t.Fatalf("native image is %dx%d, want full pane 62x17", img.Width, img.Height)
	}
	// paneTop = song pane (12+2) + queue pane (7+2) = 23, so Y = 24.
	if img.X != 1 || img.Y != 24 || img.Y+img.Height > m.height {
		t.Fatalf("native image at (%d,%d), want (1,24) in side pane", img.X, img.Y)
	}
	if img.Image != m.coverArt || img.Fit != tea.FitContain {
		t.Fatal("native image must carry the cover art with FitContain")
	}
	if strings.Contains(ansi.Strip(contentStr), "█") {
		t.Fatal("native mode must not render mosaic blocks")
	}
}

func TestFooterCoverArtSize(t *testing.T) {
	InitStyles()
	api.AppConfig.Theme.DisplayAlbumArt = true
	t.Cleanup(func() { api.AppConfig.Theme.DisplayAlbumArt = false })

	m := model{
		width:      160,
		height:     45,
		coverArt:   solidImage(500, 500),
		queue:      []api.Song{{Title: "Song", Artist: "Artist", Album: "Album"}},
		queueIndex: 0,
	}

	// Half-block terminals use the mosaic fallback.
	m.imageSupportKnown = true
	m.imageSupport.Protocol = tea.ImageProtocolHalfBlocks

	contentStr, img := footerContent(m)
	if img != nil {
		t.Fatal("expected no native image in fallback mode")
	}
	content := ansi.Strip(contentStr)
	rows, runs := 0, 0
	for _, line := range strings.Split(content, "\n") {
		if run := blockRun(line); run > 0 {
			rows++
			if run > runs {
				runs = run
			}
		}
	}

	if runs != footerCoverArtWidth || rows != footerCoverArtHeight {
		t.Fatalf("footer art block is %dx%d, want %dx%d", runs, rows, footerCoverArtWidth, footerCoverArtHeight)
	}
}

func TestFooterCoverArtNative(t *testing.T) {
	InitStyles()
	api.AppConfig.Theme.DisplayAlbumArt = true
	t.Cleanup(func() { api.AppConfig.Theme.DisplayAlbumArt = false })

	m := model{
		width:             160,
		height:            45,
		coverArt:          solidImage(500, 500),
		queue:             []api.Song{{Title: "Song", Artist: "Artist", Album: "Album"}},
		queueIndex:        0,
		imageSupportKnown: true,
		imageSupport:      tea.ImageSupportMsg{Protocol: tea.ImageProtocolSixel},
	}

	_, img := footerContent(m)
	if img == nil {
		t.Fatal("expected a native footer image")
	}
	if img.X != 3 || img.Y != 2 || img.Width != footerCoverArtWidth || img.Height != footerCoverArtHeight {
		t.Fatalf("footer image = %+v, want X=3 Y=2 %dx%d", *img, footerCoverArtWidth, footerCoverArtHeight)
	}
}
