package tui

import (
	"errors"
	"regexp"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/JackWithOneEye/conwaymore/internal/protocol"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"
)

// At 80x24 the header wraps and an error adds a line, so the view is taller than
// the terminal. The grid's bottom border must stay, and lines go missing at the top.
func TestViewTallerThanTerminalKeepsBottom(t *testing.T) {
	m := &UIModel{}
	m.Init()
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m.Update(saveGameResult{Err: errors.New("save failed")})

	content := m.View().Content
	require.Equal(t, 24, lipgloss.Height(content))
	lines := strings.Split(ansi.Strip(content), "\n")
	require.Equal(t, "Error: save failed", strings.TrimSpace(lines[0]))
	require.Equal(t, "╰"+strings.Repeat("─", 78)+"╯", lines[23])
}

// Without colours, the cells keep theirs because they are the game's content, and
// nothing else is styled, whether or not a modal is open.
func TestNoColorKeepsOnlyCellColors(t *testing.T) {
	m := &UIModel{NoColor: true}
	m.Init()
	g := m.game.(*gameModel)
	g.worldSize = 128
	g.cells = []protocol.Cell{{Colour: 0x123456}}
	m.Update(tea.WindowSizeMsg{Width: 140, Height: 45})
	m.Update(saveGameResult{Err: errors.New("save failed")})

	cell := regexp.MustCompile(`\x1b\[38;2;18;52;86m██\x1b\[0?m`)
	for _, modal := range []foregroundType{-1, Help, ColorPicker, PatternSelector} {
		m.foregroundVisible = modal >= 0
		m.foreground.(*foregroundModel).fgType = modal
		content := m.View().Content
		require.Len(t, cell.FindAllString(content, -1), 1, "modal %d", modal)
		require.NotContains(t, cell.ReplaceAllString(content, ""), "\x1b", "modal %d", modal)
	}
}
