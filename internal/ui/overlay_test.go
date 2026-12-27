package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	zone "github.com/lrstanley/bubblezone/v2"

	"github.com/MattiaPun/SubTUI/v2/internal/api"
)

func TestCompositeCenteredOverlaysForeground(t *testing.T) {
	bg := "0123456789\n0123456789\n0123456789\n0123456789\n0123456789"
	fg := "AB\nCD"

	got := compositeCentered(fg, bg)
	lines := strings.Split(got, "\n")
	if len(lines) != 5 {
		t.Fatalf("expected 5 lines, got %d: %q", len(lines), got)
	}
	// fg (2 wide, 2 tall) is centred in a 10x5 background: x=4, y=1.
	if lines[1] != "0123AB6789" || lines[2] != "0123CD6789" {
		t.Fatalf("foreground not centred: %q", got)
	}
	if lines[0] != "0123456789" || lines[4] != "0123456789" {
		t.Fatalf("background lines outside overlay changed: %q", got)
	}
}

func TestCompositeCenteredClipsOversizedForeground(t *testing.T) {
	// The help popup (74x32) on a 50x25 terminal takes the oversized
	// path: the result must stay exactly 50x25, truncated, not
	// returned larger than the screen.
	bgLines := make([]string, 25)
	for i := range bgLines {
		bgLines[i] = strings.Repeat("x", 50)
	}
	bg := strings.Join(bgLines, "\n")
	fgLines := make([]string, 32)
	for i := range fgLines {
		fgLines[i] = strings.Repeat("0123456789", 8)[:74] // 74 wide
	}
	fg := strings.Join(fgLines, "\n")

	got := compositeCentered(fg, bg)
	lines := strings.Split(got, "\n")
	if len(lines) != 25 {
		t.Fatalf("oversized composite has %d lines, want 25", len(lines))
	}
	for i, line := range lines {
		if len(line) != 50 {
			t.Fatalf("oversized composite line %d is %d wide, want 50", i, len(line))
		}
	}
	if lines[0][:10] != "0123456789" {
		t.Fatalf("oversized composite lost the foreground content: %q", lines[0][:10])
	}
	// A foreground taller than the background but narrower takes the
	// same clipping path: first bgHeight lines, padded to bgWidth.
	got = compositeCentered("AB\nCD\nEF", "0123456789\n0123456789")
	lines = strings.Split(got, "\n")
	if len(lines) != 2 || lines[0] != "AB        " || lines[1] != "CD        " {
		t.Fatalf("tall foreground composite = %q, want AB/CD padded to 10", got)
	}
}

func TestCompositeCenteredSingleLineAndEmpty(t *testing.T) {
	if got := compositeCentered("fg", "bg"); got != "fg" {
		t.Fatalf("single-line composite = %q, want fg", got)
	}
	if got := compositeCentered("", "bg"); got != "bg" {
		t.Fatalf("empty foreground = %q, want bg", got)
	}
	if got := compositeCentered("fg", ""); got != "fg" {
		t.Fatalf("empty background = %q, want fg", got)
	}
}

func TestViewDeclaresAltScreenAndTitle(t *testing.T) {
	zone.NewGlobal()

	m := InitialModel(false)
	m.width = 100
	m.height = 30

	v := m.View()
	if !v.AltScreen {
		t.Fatal("expected View to enable the alt screen")
	}
	if v.WindowTitle != "SubTUI" {
		t.Fatalf("expected default window title %q, got %q", "SubTUI", v.WindowTitle)
	}
	if v.MouseMode != tea.MouseModeNone {
		t.Fatalf("expected MouseModeNone when mouse support is off, got %v", v.MouseMode)
	}
}

func TestViewProgressBar(t *testing.T) {
	zone.NewGlobal()

	m := InitialModel(false)
	m.width = 100
	m.height = 30
	m.playerStatus.Title = "Song"
	m.playerStatus.Duration = 10
	m.playerStatus.Current = 5

	if got := m.View().ProgressBar; got == nil || got.Value != 50 {
		t.Fatalf("expected progress bar at 50, got %+v", got)
	}

	m.playerStatus.Duration = 0
	if m.View().ProgressBar != nil {
		t.Fatal("expected no progress bar without a duration")
	}
}

func TestViewEnablesMouseWhenConfigured(t *testing.T) {
	zone.NewGlobal()

	api.AppConfig.App.MouseSupport = true
	t.Cleanup(func() { api.AppConfig.App.MouseSupport = false })

	m := InitialModel(false)
	m.width = 100
	m.height = 30

	if m.View().MouseMode != tea.MouseModeCellMotion {
		t.Fatal("expected a mouse mode when mouse support is enabled")
	}
}
