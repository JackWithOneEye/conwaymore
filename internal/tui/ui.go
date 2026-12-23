// Package tui
package tui

import (
	"strings"
	"sync/atomic"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/JackWithOneEye/conwaymore/internal/protocol"
	"github.com/charmbracelet/x/ansi"
)

type quitMessage struct{}

type UIModel struct {
	APIHost string
	GameID  int64
	NoColor bool // draw everything but the grid's cells without colours and text styles

	game              tea.Model
	foreground        tea.Model
	foregroundVisible bool
	termHeight        int
}

func (m *UIModel) Init() tea.Cmd {
	cmds := []tea.Cmd{}

	host := m.APIHost
	if host == "" {
		host = "localhost:8080"
	}

	m.game = &gameModel{
		grid:         make([][]uint32, 20),
		cells:        []protocol.Cell{},
		width:        40,
		height:       20,
		running:      false,
		saving:       false,
		connected:    false,
		apiHost:      host,
		gameID:       m.GameID,
		noColor:      m.NoColor,
		speed:        atomic.Uint32{},
		termWidth:    80,
		currentColor: 0xFFFFFF, // Default to white
		spinner:      spinner.New(spinner.WithSpinner(spinner.Dot), spinner.WithStyle(lipgloss.NewStyle().Foreground(lipgloss.Color("205")))),
	}
	cmds = append(cmds, m.game.Init())

	m.foreground = &foregroundModel{}
	cmds = append(cmds, m.foreground.Init())

	m.foregroundVisible = false

	return tea.Batch(cmds...)
}

func (m *UIModel) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	cmds := []tea.Cmd{}

	passToGame := func() {
		gm, gmCmd := m.game.Update(message)
		m.game = gm
		cmds = append(cmds, gmCmd)
	}

	passToForeground := func() {
		fm, fmCmd := m.foreground.Update(message)
		m.foreground = fm
		cmds = append(cmds, fmCmd)
	}

	switch msg := message.(type) {
	case colorSelectedMessage:
		m.foregroundVisible = false
		passToGame()
		return m, tea.Batch(cmds...)
	case patternSelectedMessage:
		m.foregroundVisible = false
		passToGame()
		return m, tea.Batch(cmds...)
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			_, cmd := m.game.Update(quitMessage{})
			return m, tea.Batch(cmd, tea.Quit)
		case "esc":
			m.foregroundVisible = false
			// Always pass escape to game in case it's in pattern placement mode
			passToGame()
			return m, tea.Batch(cmds...)
		case "?", "ctrl+p", "ctrl+n":
			m.foregroundVisible = true
			// Sync current color from game to foreground when opening pattern selector
			if msg.String() == "ctrl+n" {
				if gm, ok := m.game.(*gameModel); ok {
					if fm, ok := m.foreground.(*foregroundModel); ok {
						fm.SetCurrentColor(gm.currentColor)
					}
				}
			}
		}
		if !m.foregroundVisible {
			passToGame()
		} else {
			passToForeground()
		}
	case tea.MouseMsg:
		if !m.foregroundVisible {
			passToGame()
		}
	case tea.WindowSizeMsg:
		m.termHeight = msg.Height
		passToGame()
		passToForeground()
	default:
		passToGame()
		passToForeground()
	}

	return m, tea.Batch(cmds...)
}

func (m *UIModel) View() tea.View {
	content := m.game.View().Content
	if m.foregroundVisible {
		fg := m.foreground.View().Content
		if m.NoColor {
			fg = ansi.Strip(fg)
		}
		content = overlayCentered(fg, content)
	}
	// Bubble Tea cuts content taller than the terminal at the bottom. Cut it at the
	// top instead, so that wrapped headers and error lines don't push out the grid.
	if lines := strings.Split(content, "\n"); m.termHeight > 0 && len(lines) > m.termHeight {
		content = strings.Join(lines[len(lines)-m.termHeight:], "\n")
	}
	v := tea.NewView(content)
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	return v
}

// overlayCentered draws fg over the centre of bg. If fg doesn't fit, it covers bg's
// full width from the left edge, or full height with its top and bottom cut off.
func overlayCentered(fg, bg string) string {
	fgWidth, fgHeight := lipgloss.Size(fg)
	bgWidth, bgHeight := lipgloss.Size(bg)
	if fgWidth >= bgWidth && fgHeight >= bgHeight {
		return fg
	}
	x := max(0, bgWidth/2-fgWidth/2)
	y := bgHeight/2 - fgHeight/2
	return lipgloss.NewCanvas(max(bgWidth, fgWidth), bgHeight).
		Compose(lipgloss.NewCompositor(
			lipgloss.NewLayer(bg),
			lipgloss.NewLayer(fg).X(x).Y(y).Z(1),
		)).
		Render()
}
