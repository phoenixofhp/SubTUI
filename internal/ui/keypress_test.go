package ui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/MattiaPun/SubTUI/v2/internal/api"
	zone "github.com/lrstanley/bubblezone/v2"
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

func TestPhysicalKeyString(t *testing.T) {
	tests := []struct {
		name string
		key  tea.Key
		want string
	}{
		// AZERTY: the physical 'q' key produces 'a', but BaseCode is 'q'.
		{"AZERTY physical q", tea.Key{Code: 'a', BaseCode: 'q'}, "q"},
		// Shift is folded into letter case, matching bindings like 'G'.
		{"shift+g", tea.Key{Code: 'G', BaseCode: 'g', Mod: tea.ModShift}, "G"},
		{"ctrl+c", tea.Key{Code: 'c', BaseCode: 'c', Mod: tea.ModCtrl}, "ctrl+c"},
		// Shifted punctuation uses the US symbol for the physical key.
		{"shift+slash", tea.Key{Code: '?', BaseCode: '/', Mod: tea.ModShift}, "?"},
		{"plain slash", tea.Key{Code: '/', BaseCode: '/'}, "/"},
		// Special keys stay layout independent.
		{"enter", tea.Key{Code: tea.KeyEnter}, "enter"},
		{"shift+tab", tea.Key{Code: tea.KeyTab, Mod: tea.ModShift}, "shift+tab"},
		// Without BaseCode, fall back to the textual representation.
		{"fallback k", tea.Key{Code: 'k', Text: "k"}, "k"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := physicalKeyString(tea.KeyPressMsg(tc.key)); got != tc.want {
				t.Fatalf("physicalKeyString(%+v) = %q, want %q", tc.key, got, tc.want)
			}
		})
	}
}

func TestHandlesKeysHardQuitPhysical(t *testing.T) {
	// The 'q' quit binding must fire on the physical q key even when the
	// layout reports 'a' for it.
	api.AppConfig.Keybinds.Global.HardQuit = []string{"q"}
	t.Cleanup(func() { api.AppConfig.Keybinds.Global.HardQuit = nil })

	_, cmd := InitialModel(false).handlesKeys(
		tea.KeyPressMsg(tea.Key{Code: 'a', BaseCode: 'q'}),
	)
	if cmd == nil {
		t.Fatal("physical hard quit did not return a command")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatalf("physical hard quit did not return QuitMsg, got %T", cmd())
	}
}

func TestViewRequestsKeyboardEnhancements(t *testing.T) {
	zone.NewGlobal()
	defer zone.Close()

	m := InitialModel(false)
	m.width = 100
	m.height = 30
	v := m.View()
	if !v.KeyboardEnhancements.ReportAlternateKeys {
		t.Fatal("expected View to request alternate key values")
	}
	if !v.KeyboardEnhancements.ReportAllKeysAsEscapeCodes ||
		!v.KeyboardEnhancements.ReportAssociatedText {
		t.Fatal("expected View to request all keys as escape codes with associated text")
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
