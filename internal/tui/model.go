package tui

import (
	"strconv"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/uiprefs"
)

// minWidth and minHeight are the smallest terminal the frame is drawn in.
const (
	minWidth  = 40
	minHeight = 12
)

// model is the state of the interface. Every change of state ends in refresh, which draws the frame once and
// keeps its click targets, so a click always meets the screen the person sees.
type model struct {
	dir    string
	prefs  uiprefs.Prefs
	schema uiprefs.Schema

	areas   []area
	themes  *kit.ThemeSet
	keys    *kit.Keymap
	text    kit.Translator
	frame   *kit.Frame
	styles  kit.Styles
	profile kit.ColorProfile
	charset kit.CharsetMode
	// fg and bg are what the terminal reported; both are needed for the terminal theme.
	fg, bg kit.Color
	term   *kit.TerminalColors

	width, height int
	area          kit.AreaID
	help          *kit.Help
	message       *kit.Message
	mouse         *kit.MouseMap
	view          string
}

// newModel loads the settings of the device from dir and builds the interface.
func newModel(dir string, profile kit.ColorProfile, charset kit.CharsetMode) (*model, error) {
	as := areas()
	ids := make([]string, len(as))
	for i, a := range as {
		ids[i] = string(a.ID)
	}
	if err := kit.CheckAreas(kitAreas(as)); err != nil {
		return nil, err
	}
	themes, err := kit.NewThemeSet(nil)
	if err != nil {
		return nil, err
	}
	schema := uiprefs.Schema{Themes: themes.Names(), Areas: ids, DefaultArea: ids[0]}
	prefs, warnings := uiprefs.LoadWarnings(uiprefs.Path(dir), schema)
	keys, err := kit.NewKeymap(keyTable(len(as)), charset)
	if err != nil {
		return nil, err
	}
	m := &model{dir: dir, prefs: prefs, schema: schema, areas: as, themes: themes, keys: keys, profile: profile,
		charset: charset, area: kit.AreaID(prefs.Start)}
	if err := m.rebuildText(); err != nil {
		return nil, err
	}
	if len(warnings) > 0 {
		m.message = &kit.Message{Kind: kit.MessageWarning, Text: warnings[0].Format(m.text)}
	}
	m.restyle()
	return m, nil
}

// rebuildText builds the translator and the frame again for the language in force.
func (m *model) rebuildText() error {
	text, err := kit.NewTranslator(uiprefs.Language(m.prefs.Language), catalog(), m.keys)
	if err != nil {
		return err
	}
	m.text, m.frame = text, kit.NewFrame(m.keys, text)
	return nil
}

// restyle resolves the theme in force; a theme the set does not know falls back to the terminal theme.
func (m *model) restyle() {
	var known bool
	m.styles, known = m.themes.Resolve(m.prefs.Theme, m.profile, m.charset, m.term)
	if !known {
		m.prefs.Theme = kit.ThemeTerminal
		m.styles, _ = m.themes.Resolve(m.prefs.Theme, m.profile, m.charset, m.term)
	}
}

func (m *model) Init() tea.Cmd {
	if m.themes.AsksTerminalColors(m.prefs.Theme, m.profile) {
		return tea.Batch(tea.RequestForegroundColor, tea.RequestBackgroundColor)
	}
	return nil
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := m.handle(msg)
	m.refresh()
	return m, cmd
}

func (m *model) handle(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case kit.InputBatch:
		var cmds []tea.Cmd
		for _, one := range msg {
			cmds = append(cmds, m.handle(one))
		}
		return tea.Batch(cmds...)
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.ForegroundColorMsg:
		m.fg = kit.ColorOf(msg.Color)
		m.takeTerminalColors()
	case tea.BackgroundColorMsg:
		m.bg = kit.ColorOf(msg.Color)
		m.takeTerminalColors()
	case tea.KeyPressMsg:
		return m.key(msg)
	case tea.MouseClickMsg:
		// The help is keyboard only, so a click never reaches the screen behind it.
		if m.help == nil {
			if res := m.mouse.Handle(msg); res.Handled {
				return m.click(res)
			}
		}
	}
	return nil
}

func (m *model) takeTerminalColors() {
	if m.fg != "" && m.bg != "" {
		m.term = &kit.TerminalColors{Foreground: m.fg, Background: m.bg}
		m.restyle()
	}
}

func (m *model) key(msg tea.KeyPressMsg) tea.Cmd {
	if m.help != nil {
		if msg.String() == "ctrl+c" {
			return tea.Quit
		}
		if act, ok := m.help.Update(msg); ok && (act == actBack || act == actHelp) {
			m.help = nil
		}
		return nil
	}
	if action, ok := m.keys.Match(msg, kit.InputNavigation); ok {
		return m.run(action, kit.KeyName(msg))
	}
	return nil
}

func (m *model) click(res kit.MouseResult) tea.Cmd {
	switch {
	case res.Action != "":
		return m.run(res.Action, "")
	case res.Area != "":
		m.area = res.Area
	}
	return nil
}

// run does one action; key is the key that triggered it, empty for a click.
func (m *model) run(action kit.ActionID, key string) tea.Cmd {
	switch action {
	case actQuit, actForceQuit:
		return tea.Quit
	case actArea:
		if n, err := strconv.Atoi(key); err == nil && n >= 1 && n <= len(m.areas) {
			m.area = m.areas[n-1].ID
		}
	case actLeft:
		m.area = kit.StepArea(kitAreas(m.areas), m.area, -1)
	case actRight:
		m.area = kit.StepArea(kitAreas(m.areas), m.area, 1)
	case actTheme:
		m.prefs.Theme = m.themes.Step(m.prefs.Theme, 1)
		m.restyle()
		m.save()
	case actLanguage:
		if m.prefs.Language == uiprefs.LanguageGerman {
			m.prefs.Language = uiprefs.LanguageEnglish
		} else {
			m.prefs.Language = uiprefs.LanguageGerman
		}
		if err := m.rebuildText(); err != nil {
			m.message = &kit.Message{Kind: kit.MessageError, Text: err.Error()}
			return nil
		}
		m.save()
	case actHelp, actHelpF9:
		m.openHelp()
	}
	return nil
}
