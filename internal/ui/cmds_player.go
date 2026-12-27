package ui

import (
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/MattiaPun/SubTUI/v2/internal/player"
)

func syncPlayerCmd() tea.Cmd {
	return tea.Tick(time.Millisecond*500, func(t time.Time) tea.Msg {
		return statusMsg(player.GetPlayerStatus())
	})
}
