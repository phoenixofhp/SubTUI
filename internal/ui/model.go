package ui

import (
	"image"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/MattiaPun/SubTUI/v2/internal/api"
	"github.com/MattiaPun/SubTUI/v2/internal/integration"
	"github.com/MattiaPun/SubTUI/v2/internal/player"
)

var albumTypes = []string{"All", "Random", "Favorites", "Recently Added", "Recently Played", "Most Played"}

// --- MODEL ---
type model struct {
	textInput    textinput.Model
	songs        []api.Song
	songsPrev    []api.Song
	albums       []api.Album
	albumsPrev   []api.Album
	artists      []api.Artist
	artistsPrev  []api.Artist
	playlists    []api.Playlist
	playerStatus player.PlayerStatus

	// Navigation State
	focus          int
	cursorMain     int
	cursorMainPrev int
	cursorSide     int
	sideOffset     int
	cursorPopup    int
	mainOffset     int
	mainOffsetPrev int

	// Window Dimensions
	width  int
	height int

	// windowTitle is declared on the View in Bubble Tea v2 instead of
	// being set imperatively via tea.SetWindowTitle commands.
	windowTitle string

	// View Mode
	viewMode        int
	filterMode      int
	displayMode     int
	displayModePrev int

	// Cover Art
	coverArt image.Image

	// Image support reported by Bubble Tea v2 via ImageSupportMsg. The
	// protocol decides whether cover art is drawn natively (Kitty, Sixel,
	// iTerm2) or falls back to the mosaic rendering.
	imageSupport      tea.ImageSupportMsg
	imageSupportKnown bool

	// Keyboard enhancements reported via KeyboardEnhancementsMsg. When
	// alternate key values are available, BaseCode matching makes keybinds
	// independent of the user's keyboard layout.
	keyboardEnhancements tea.KeyboardEnhancementsMsg

	// App State
	err                error
	loading            bool
	lastPlayedSongPath string
	scrobbled          bool
	loginErr           string
	discordRPC         bool
	notify             bool
	readOnly           bool

	// Integrations
	dbusInstance    *integration.Instance
	discordInstance *integration.DiscordInstance

	// Queue System
	queue      []api.Song
	queueIndex int
	loopMode   int

	// Stars
	starredMap map[string]bool

	// Login State
	loginInputs []textinput.Model
	loginFocus  int
	loginType   int

	// Input State
	lastKey string

	// View States
	showMediaPlayer bool
	showHelp        bool
	showPlaylists   bool
	showRating      bool

	// Pagination State
	lastSearchQuery string
	albumListType   string
	pageOffset      int
	pageHasMore     bool

	// Live search: typing schedules a debounced search, the sequence number
	// discards timers that belong to an older query.
	liveSearchSeq int

	// Song sort mode (in a playlist)
	songSortBy  int
	songSortAsc bool

	// Selection state
	showSelection   bool
	selectionAnchor int
	selectionMap    map[int]bool

	// Mouse state
	lastClickTime time.Time
	lastClickId   string

	// Lyrics
	songLyrics      []api.StructuredLyrics
	songLinesOffset int
	lyricsSongID    string
	lyricsLoading   bool
}

type loginResultMsg struct {
	err error
}

type songsResultMsg struct {
	songs []api.Song
}

type albumsResultMsg struct {
	albums []api.Album
}

type artistsResultMsg struct {
	artists []api.Artist
}

type playlistResultMsg struct {
	playlists []api.Playlist
}

type shuffledSongsMsg struct {
	songs      []api.Song
	updateView bool
}

type starredResultMsg struct {
	result *api.SearchResult3
}

type playQueueResultMsg struct {
	result *api.PlayQueue
}

// liveSearchTickMsg fires after the typing pause that ends a live search.
type liveSearchTickMsg struct {
	query string
	seq   int
}

type viewStarredSongsMsg *api.SearchResult3

type coverArtMsg struct {
	img image.Image
}

type createShareMsg struct {
	url string
}

type getLyricsMsg struct {
	id     string
	result []api.StructuredLyrics
}

type radioResultMsg []api.Song

type errMsg struct {
	err error
}

type statusMsg player.PlayerStatus

type SetDBusMsg struct {
	Instance *integration.Instance
}

type SetDiscordMsg struct {
	Instance *integration.DiscordInstance
}
