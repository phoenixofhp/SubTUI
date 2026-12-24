package ui

import (
	"testing"

	"github.com/MattiaPun/SubTUI/v2/internal/api"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

func TestNormalizeKeyForLayout(t *testing.T) {
	tests := []struct {
		name   string
		layout string
		key    string
		want   string
	}{
		{name: "russian", layout: "ru", key: "о", want: "j"},
		{name: "russian uppercase", layout: "ru", key: "О", want: "J"},
		{name: "russian punctuation key", layout: "ru", key: "Х", want: "{"},
		{name: "russian extra key", layout: "ru", key: "ё", want: "`"},
		{name: "russian full name", layout: "Russian", key: "о", want: "j"},
		{name: "ukrainian", layout: "uk", key: "і", want: "s"},
		{name: "ukrainian xkb code", layout: "ua", key: "ї", want: "]"},
		{name: "belarusian", layout: "be", key: "і", want: "b"},
		{name: "belarusian short u", layout: "be", key: "ў", want: "o"},
		{name: "kazakh", layout: "kk", key: "і", want: "3"},
		{name: "greek", layout: "el", key: "α", want: "a"},
		{name: "greek omega", layout: "el", key: "ω", want: "v"},
		{name: "hebrew", layout: "he", key: "א", want: "t"},
		{name: "arabic", layout: "ar", key: "ض", want: "q"},
		{name: "persian", layout: "fa", key: "پ", want: "m"},
		{name: "armenian", layout: "hy", key: "ա", want: "g"},
		{name: "georgian", layout: "ka", key: "ა", want: "a"},
		{name: "thai", layout: "th", key: "ก", want: "d"},
		{name: "indian", layout: "hi", key: "क", want: "k"},
		{name: "auto russian", layout: "auto", key: "о", want: "j"},
		{name: "auto greek", layout: "auto", key: "α", want: "a"},
		{name: "auto hebrew", layout: "auto", key: "א", want: "t"},
		{name: "auto arabic", layout: "auto", key: "ض", want: "q"},
		{name: "multi rune", layout: "ru", key: "пп", want: "gg"},
		{name: "alt prefix", layout: "ru", key: "alt+о", want: "alt+j"},
		{name: "disabled", layout: "off", key: "о", want: "о"},
		{name: "english unchanged", layout: "ru", key: "j", want: "j"},
		{name: "control key unchanged", layout: "ru", key: "ctrl+c", want: "ctrl+c"},
		{name: "special key unchanged", layout: "ru", key: "shift+tab", want: "shift+tab"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := normalizeKeyForLayout(tt.key, tt.layout); got != tt.want {
				t.Fatalf("normalizeKeyForLayout(%q, %q) = %q, want %q", tt.key, tt.layout, got, tt.want)
			}
		})
	}
}

func TestNormalizeKeyUsesConfiguredLayout(t *testing.T) {
	oldLayout := api.AppConfig.App.KeyboardLayout
	t.Cleanup(func() { api.AppConfig.App.KeyboardLayout = oldLayout })

	api.AppConfig.App.KeyboardLayout = "off"
	if got := normalizeKey("о"); got != "о" {
		t.Fatalf("normalizeKey with layout off = %q, want %q", got, "о")
	}

	api.AppConfig.App.KeyboardLayout = "el"
	if got := normalizeKey("α"); got != "a" {
		t.Fatalf("normalizeKey with Greek layout = %q, want a", got)
	}
}

func TestKeyMatchesIgnoresKeyboardLayout(t *testing.T) {
	if !keyMatches("о", []string{"j", "down"}) {
		t.Fatal("Russian 'о' did not match Latin 'j'")
	}
	if !keyMatches("J", []string{"О"}) {
		t.Fatal("Latin 'J' did not match Russian 'О' binding")
	}
	if !keyMatches("α", []string{"a"}) {
		t.Fatal("Greek 'α' did not match Latin 'a'")
	}
	if keyMatches("о", []string{"k", "up"}) {
		t.Fatal("Russian 'о' unexpectedly matched 'k'")
	}
}

func TestRussianLayoutNavigation(t *testing.T) {
	oldKeybinds := api.AppConfig.Keybinds
	t.Cleanup(func() { api.AppConfig.Keybinds = oldKeybinds })

	api.AppConfig.Keybinds.Navigation.Down = []string{"j", "down"}
	api.AppConfig.Keybinds.Navigation.Up = []string{"k", "up"}

	m := model{
		focus:        focusMain,
		viewMode:     viewList,
		displayMode:  displaySongs,
		height:       30,
		selectionMap: make(map[int]bool),
		songs: []api.Song{
			{ID: "1"},
			{ID: "2"},
			{ID: "3"},
		},
	}

	next, _ := m.handlesKeys(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'о'}})
	m = next.(model)
	if m.cursorMain != 1 {
		t.Fatalf("cursor after Russian 'о' (j) = %d, want 1", m.cursorMain)
	}

	next, _ = m.handlesKeys(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'л'}})
	m = next.(model)
	if m.cursorMain != 0 {
		t.Fatalf("cursor after Russian 'л' (k) = %d, want 0", m.cursorMain)
	}
}

func TestNonLatinLayoutStillTypesInSearch(t *testing.T) {
	ti := textinput.New()
	ti.Focus()

	m := model{
		textInput:    ti,
		focus:        focusSearch,
		selectionMap: make(map[int]bool),
	}

	next, _ := m.handlesKeys(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'о'}})
	m = next.(model)
	if got := m.textInput.Value(); got != "о" {
		t.Fatalf("search input value = %q, want %q", got, "о")
	}
}
