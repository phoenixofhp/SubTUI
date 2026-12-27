package ui

import (
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/MattiaPun/SubTUI/v2/internal/api"
)

func InitialModel(readOnly bool) model {
	ti := textinput.New()
	ti.Placeholder = "Search songs..."
	ti.Focus()
	ti.CharLimit = 156
	ti.SetWidth(50)

	startMode := viewList
	if api.AppServerConfig.Server.URL == "" ||
		(api.AppServerConfig.Server.AuthMethod == "plaintext" && (api.AppServerConfig.Server.Username == "" || api.AppServerConfig.Server.Password == "")) ||
		(api.AppServerConfig.Server.AuthMethod == "hashed" && (api.AppServerConfig.Server.Username == "" || api.AppServerConfig.Server.PasswordToken == "" || api.AppServerConfig.Server.PasswordSalt == "")) ||
		(api.AppServerConfig.Server.AuthMethod == "api_key" && (api.AppServerConfig.Server.Username == "" || api.AppServerConfig.Server.ApiKey == "")) {
		startMode = viewLogin
	}

	return model{
		textInput:          ti,
		songs:              []api.Song{},
		focus:              focusSearch,
		cursorMain:         0,
		cursorSide:         0,
		cursorPopup:        0,
		showSelection:      false,
		selectionAnchor:    -1,
		selectionMap:       make(map[int]bool),
		viewMode:           startMode,
		filterMode:         filterSongs,
		displayMode:        displaySongs,
		starredMap:         make(map[string]bool),
		lastPlayedSongPath: "",
		loginInputs:        initialLoginInputs(),
		lastKey:            "",
		showMediaPlayer:    false,
		showHelp:           false,
		showPlaylists:      false,
		discordRPC:         !readOnly && api.AppConfig.App.DiscordRPC,
		notify:             !readOnly && api.AppConfig.App.Notifications,
		readOnly:           readOnly,
	}
}

func (m model) Init() tea.Cmd {
	var cmds []tea.Cmd
	cmds = append(cmds, textinput.Blink)
	// Ask how the terminal draws images so cover art can use the native
	// renderer (Kitty/Sixel/iTerm2) instead of the mosaic fallback.
	cmds = append(cmds, tea.RequestImageSupport)
	// Ask for the terminal background colour. compat.HasDarkBackground is
	// only probed at package init, before the terminal is in raw mode, so
	// adaptive colours must be re-evaluated once the reply arrives.
	cmds = append(cmds, tea.RequestBackgroundColor)

	if m.viewMode == viewList {
		cmds = append(cmds, attemptLoginCmd())
	}

	return tea.Batch(cmds...)
}

func initialLoginInputs() []textinput.Model {
	inputs := make([]textinput.Model, 4)

	inputs[0] = textinput.New()
	inputs[0].Placeholder = "http(s)://music.example.com"
	inputs[0].SetWidth(30)
	inputs[0].Focus()
	inputs[0].Prompt = "URL:      "

	inputs[1] = textinput.New()
	inputs[1].Placeholder = "username"
	inputs[1].SetWidth(30)
	inputs[1].Prompt = "Username: "

	inputs[2] = textinput.New()
	inputs[2].Placeholder = "password"
	inputs[2].EchoMode = textinput.EchoPassword
	inputs[2].SetWidth(30)
	inputs[2].Prompt = "Password: "

	inputs[3] = textinput.New()
	inputs[3].SetWidth(30)

	return inputs
}
