package ui

import (
	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/compat"
	"github.com/MattiaPun/SubTUI/v2/internal/api"
)

type Styles struct {
	Subtle    compat.AdaptiveColor
	Highlight compat.AdaptiveColor
	Special   compat.AdaptiveColor
	Filtered  compat.AdaptiveColor
}

var Theme Styles

var (
	subtleStyle          lipgloss.Style
	highlightStyle       lipgloss.Style
	specialStyle         lipgloss.Style
	filteredStyle        lipgloss.Style
	borderStyle          lipgloss.Style
	activeBorderStyle    lipgloss.Style
	loginBoxStyle        lipgloss.Style
	loginHeaderStyle     lipgloss.Style
	loginHelpStyle       lipgloss.Style
	popupStyle           lipgloss.Style
	cursorStyle          lipgloss.Style
	cursorFocusedStyle   lipgloss.Style
	currentPlaySongStyle lipgloss.Style
	selectionStyle       lipgloss.Style
)

func checkColors(colors []string) compat.AdaptiveColor {
	if len(colors) == 0 {
		return compat.AdaptiveColor{Light: lipgloss.NoColor{}, Dark: lipgloss.NoColor{}}
	}

	if len(colors) == 1 {
		c := lipgloss.Color(colors[0])
		return compat.AdaptiveColor{Light: c, Dark: c}
	}

	return compat.AdaptiveColor{Light: lipgloss.Color(colors[0]), Dark: lipgloss.Color(colors[1])}
}

func InitStyles() {
	Theme.Subtle = checkColors(api.AppConfig.Theme.Subtle)
	Theme.Highlight = checkColors(api.AppConfig.Theme.Highlight)
	Theme.Special = checkColors(api.AppConfig.Theme.Special)
	Theme.Filtered = checkColors(api.AppConfig.Theme.Filtered)

	// Subtle
	subtleStyle = lipgloss.NewStyle().
		Foreground(Theme.Subtle)

	// Highlight
	highlightStyle = lipgloss.NewStyle().
		Foreground(Theme.Highlight)

	// Speci1al
	specialStyle = lipgloss.NewStyle().
		Foreground(Theme.Special)

	// Filtered
	filteredStyle = lipgloss.NewStyle().
		Foreground(Theme.Filtered)

	// Global Borders
	borderStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(Theme.Subtle)

	// Focused Border (Brighter)
	activeBorderStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(Theme.Highlight)

	loginBoxStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(Theme.Highlight).
		Padding(1, 4).
		Align(lipgloss.Center)

	// The "Welcome" header
	loginHeaderStyle = lipgloss.NewStyle().
		Foreground(Theme.Special).
		Bold(true).
		MarginBottom(1)

	// The footer instruction
	loginHelpStyle = lipgloss.NewStyle().
		Foreground(Theme.Subtle).
		MarginTop(2)

	// The popup
	popupStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(Theme.Highlight).
		Padding(1, 2)

	// Cursor
	cursorStyle = highlightStyle

	// Cursor Focused
	cursorFocusedStyle = lipgloss.NewStyle().
		Foreground(Theme.Highlight).
		Bold(true)

	// Current playing song
	currentPlaySongStyle = lipgloss.NewStyle().
		Foreground(Theme.Special)

	// Selection Style
	selectionStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#000000")).
		Background(lipgloss.Color("#a8a8a8"))
}
