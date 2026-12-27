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

func TestHandleBackgroundColorSetsDarkFlag(t *testing.T) {
	old := compat.HasDarkBackground
	t.Cleanup(func() { compat.HasDarkBackground = old })

	m := InitialModel(false)
	m.handleBackgroundColor(tea.BackgroundColorMsg{Color: color.RGBA{R: 0, G: 0, B: 0, A: 255}})
	if !compat.HasDarkBackground {
		t.Fatal("expected dark flag after dark background reply")
	}
}
