package ui

import (
	"image/color"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/compat"
	"github.com/MattiaPun/SubTUI/v2/internal/api"
	zone "github.com/lrstanley/bubblezone/v2"
)

func TestBaseViewFillsTerminal(t *testing.T) {
	zone.NewGlobal()
	defer zone.Close()
	InitStyles()

	for _, tc := range []struct{ w, h int }{
		{160, 45}, {80, 30}, {120, 40}, {50, 25},
	} {
		m := model{width: tc.w, height: tc.h}
		content, _ := m.BaseView()
		if got := lipgloss.Height(content); got != tc.h {
			t.Fatalf("BaseView %dx%d: height %d", tc.w, tc.h, got)
		}
		if got := lipgloss.Width(content); got != tc.w {
			t.Fatalf("BaseView %dx%d: width %d", tc.w, tc.h, got)
		}
	}
}

func TestMediaPlayerFillsTerminal(t *testing.T) {
	zone.NewGlobal()
	defer zone.Close()
	InitStyles()

	m := model{
		width:      160,
		height:     45,
		queue:      []api.Song{{Title: "Song", Artist: "Artist", Album: "Album"}},
		queueIndex: 0,
	}
	content, _ := mediaPlayerContent(m)
	if got := lipgloss.Height(content); got != m.height {
		t.Fatalf("media player height %d, want %d", got, m.height)
	}
	if got := lipgloss.Width(content); got != m.width {
		t.Fatalf("media player width %d, want %d", got, m.width)
	}
}

func TestParseThemeColorKeepsRGBOf8DigitHex(t *testing.T) {
	c := parseThemeColor("#6B6B6BFF")
	r, g, b, _ := c.RGBA()
	if r>>8 != 0x6B || g>>8 != 0x6B || b>>8 != 0x6B {
		t.Fatalf("parseThemeColor(#6B6B6BFF) = %x %x %x, want 0x6b 0x6b 0x6b", r>>8, g>>8, b>>8)
	}
	r2, _, _, _ := parseThemeColor("#874BFD").RGBA()
	if r2>>8 != 0x87 {
		t.Fatalf("plain 6-digit hex parsed as %x, want 0x87", r2>>8)
	}
}

func TestViewFillsTerminalAfterResize(t *testing.T) {
	zone.NewGlobal()
	defer zone.Close()
	InitStyles()
	api.AppServerConfig.Server.URL = "http://example.com"
	t.Cleanup(func() { api.AppServerConfig.Server.URL = "" })

	for _, tc := range []struct{ w, h int }{
		{50, 25}, {55, 30}, {60, 40}, {80, 25}, {300, 100},
	} {
		m := InitialModel(false)
		m.viewMode = viewList
		m.songs = []api.Song{{Title: "Song", Artist: "Artist"}}
		res, _ := m.Update(tea.WindowSizeMsg{Width: tc.w, Height: tc.h})
		m = res.(model)

		content, _ := m.BaseView()
		if got := lipgloss.Height(content); got != tc.h {
			t.Fatalf("%dx%d base height %d", tc.w, tc.h, got)
		}
		if got := lipgloss.Width(content); got != tc.w {
			t.Fatalf("%dx%d base width %d", tc.w, tc.h, got)
		}

		// The help popup (74x32) must be clipped to the terminal, not
		// returned as a view larger than the screen.
		m.showHelp = true
		v := m.View()
		if got := lipgloss.Height(v.Content); got != tc.h {
			t.Fatalf("%dx%d help height %d", tc.w, tc.h, got)
		}
		if got := lipgloss.Width(v.Content); got != tc.w {
			t.Fatalf("%dx%d help width %d", tc.w, tc.h, got)
		}
	}
}

func TestHandleWindowResizeClampsCursor(t *testing.T) {
	zone.NewGlobal()
	defer zone.Close()
	InitStyles()

	m := InitialModel(false)
	m.viewMode = viewList
	for i := 0; i < 200; i++ {
		m.songs = append(m.songs, api.Song{Title: "Song"})
	}
	m.cursorMain = 199
	m.mainOffset = 183

	res, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 25})
	m = res.(model)

	visibleRows := _getMainVisibleRows(m)
	if m.cursorMain < m.mainOffset || m.cursorMain >= m.mainOffset+visibleRows {
		t.Fatalf("cursor %d not visible in offset %d, %d rows", m.cursorMain, m.mainOffset, visibleRows)
	}
}

func TestPasteIntoSearch(t *testing.T) {
	zone.NewGlobal()
	defer zone.Close()
	InitStyles()
	api.AppServerConfig.Server.URL = "http://example.com"
	t.Cleanup(func() { api.AppServerConfig.Server.URL = "" })

	m := InitialModel(false)
	m.viewMode = viewList
	res, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 25})
	m = res.(model)
	res, _ = m.Update(tea.PasteMsg{Content: "hello world"})
	m = res.(model)
	if m.textInput.Value() != "hello world" {
		t.Fatalf("paste into search gave %q", m.textInput.Value())
	}
}

func TestProgramStatusReflectsLoading(t *testing.T) {
	zone.NewGlobal()
	defer zone.Close()
	InitStyles()

	m := InitialModel(false)
	m.viewMode = viewList
	if v := m.View(); v.ProgramStatus == nil || v.ProgramStatus.State != tea.ProgramStateIdle {
		t.Fatalf("expected idle program status, got %+v", v.ProgramStatus)
	}
	m.loading = true
	if v := m.View(); v.ProgramStatus.State != tea.ProgramStateWorking {
		t.Fatalf("expected working program status while loading, got %+v", v.ProgramStatus)
	}
}

func TestHandleBackgroundColorSetsDarkFlag(t *testing.T) {
	old := compat.HasDarkBackground
	t.Cleanup(func() { compat.HasDarkBackground = old })

	m := InitialModel(false)
	m.handleBackgroundColor(tea.BackgroundColorMsg{Color: color.RGBA{R: 0, G: 0, B: 0, A: 255}})
	if !compat.HasDarkBackground {
		t.Fatal("expected dark flag after dark background reply")
	}
}
