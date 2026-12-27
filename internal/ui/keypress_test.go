package ui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/MattiaPun/SubTUI/v2/internal/api"
)

func TestKeyPressStringMatchesBindings(t *testing.T) {
	// v2 KeyPressMsg.String() must still produce the binding strings used
	// in config.toml (e.g. "ctrl+c", "shift+tab", "alt+enter").
	if got := tea.KeyPressMsg(tea.Key{Code: 'c', Mod: tea.ModCtrl}).String(); got != "ctrl+c" {
		t.Fatalf("ctrl+c KeyPressMsg = %q", got)
	}
	if got := tea.KeyPressMsg(tea.Key{Code: tea.KeyTab, Mod: tea.ModShift}).String(); got != "shift+tab" {
		t.Fatalf("shift+tab KeyPressMsg = %q", got)
	}
	if got := tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter, Mod: tea.ModAlt}).String(); got != "alt+enter" {
		t.Fatalf("alt+enter KeyPressMsg = %q", got)
	}
	if got := tea.KeyPressMsg(tea.Key{Code: ' ', Text: " "}).String(); got != "space" {
		t.Fatalf("space KeyPressMsg = %q, want space", got)
	}
}

func TestHandlesKeysHardQuit(t *testing.T) {
	api.AppConfig.Keybinds.Global.HardQuit = []string{"ctrl+c"}
	t.Cleanup(func() { api.AppConfig.Keybinds.Global.HardQuit = nil })

	_, cmd := InitialModel(false).handlesKeys(tea.KeyPressMsg(tea.Key{Code: 'c', Mod: tea.ModCtrl}))
	if cmd == nil {
		t.Fatal("hard quit did not return a command")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatalf("hard quit command did not return QuitMsg, got %T", cmd())
	}
}
