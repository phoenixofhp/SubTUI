package ui

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// compositeCentered overlays fg on top of bg, centred on both axes.
//
// This replaces github.com/rmhubbert/bubbletea-overlay, which has no
// Bubble Tea v2 release (its Viewable interface still returns a string).
// The algorithm is the same as the upstream Composite for the only
// positions this app uses (Center, Center, 0, 0).
func compositeCentered(fg, bg string) string {
	if fg == "" {
		return bg
	}
	if bg == "" {
		return fg
	}
	if strings.Count(fg, "\n") == 0 && strings.Count(bg, "\n") == 0 {
		// Simple case: both are single line.
		return fg
	}

	fgWidth, fgHeight := lipgloss.Size(fg)
	bgWidth, bgHeight := lipgloss.Size(bg)

	if fgWidth > bgWidth || fgHeight > bgHeight {
		// The foreground is bigger than the terminal: clip it to the
		// background size instead of returning a view larger than the
		// screen, which the renderer would cut off unpredictably.
		lines := strings.Split(strings.ReplaceAll(fg, "\r\n", "\n"), "\n")
		for i := range lines {
			lines[i] = ansi.Truncate(lines[i], bgWidth, "")
			if w := ansi.StringWidth(lines[i]); w < bgWidth {
				lines[i] += strings.Repeat(" ", bgWidth-w)
			}
		}
		lines = lines[:min(len(lines), bgHeight)]
		for len(lines) < bgHeight {
			lines = append(lines, strings.Repeat(" ", bgWidth))
		}
		return strings.Join(lines, "\n")
	}

	x := lipgloss.Width(bg)/2 - lipgloss.Width(fg)/2
	y := lipgloss.Height(bg)/2 - lipgloss.Height(fg)/2
	x = clampOverlay(x, 0, bgWidth-fgWidth)
	y = clampOverlay(y, 0, bgHeight-fgHeight)

	fgLines := strings.Split(strings.ReplaceAll(fg, "\r\n", "\n"), "\n")
	bgLines := strings.Split(strings.ReplaceAll(bg, "\r\n", "\n"), "\n")
	var sb strings.Builder

	for i, bgLine := range bgLines {
		if i > 0 {
			sb.WriteByte('\n')
		}
		if i < y || i >= y+fgHeight {
			sb.WriteString(bgLine)
			continue
		}

		pos := 0
		if x > 0 {
			left := ansi.Truncate(bgLine, x, "")
			pos = ansi.StringWidth(left)
			sb.WriteString(left)
			if pos < x {
				sb.WriteString(strings.Repeat(" ", x-pos))
				pos = x
			}
		}

		fgLine := fgLines[i-y]
		sb.WriteString(fgLine)
		pos += ansi.StringWidth(fgLine)

		right := ansi.TruncateLeft(bgLine, pos, "")
		bgWidth := ansi.StringWidth(bgLine)
		rightWidth := ansi.StringWidth(right)
		if rightWidth <= bgWidth-pos {
			sb.WriteString(strings.Repeat(" ", bgWidth-rightWidth-pos))
		}
		sb.WriteString(right)
	}
	return sb.String()
}

func clampOverlay(v, lower, upper int) int {
	if lower > upper {
		lower, upper = upper, lower
	}
	if v < lower {
		return lower
	}
	if v > upper {
		return upper
	}
	return v
}
