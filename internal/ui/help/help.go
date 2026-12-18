package help

import (
	"fmt"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/kooler/MiddayCommander/internal/config"
	"github.com/kooler/MiddayCommander/internal/ui/overlay"
	"github.com/kooler/MiddayCommander/internal/ui/theme"
)

// DismissMsg is sent when the user closes help.
type DismissMsg struct{}

// Model is the help overlay.
type Model struct {
	keys    config.KeyBindings
	version string
	offset  int
	width   int
	height  int
}

// New creates a new help overlay.
func New(keys config.KeyBindings, version string, width, height int) Model {
	return Model{keys: keys, version: version, width: width, height: height}
}

// BoxSize returns desired box dimensions.
func (m Model) BoxSize(screenWidth, screenHeight int) (int, int) {
	w := 100
	if w > screenWidth-4 {
		w = screenWidth - 4
	}
	h := screenHeight * 3 / 4
	if h < 15 {
		h = min(15, screenHeight)
	}
	return w, h
}

// Update handles key events.
func (m Model) Update(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "q", "f1", "enter":
		return m, func() tea.Msg { return DismissMsg{} }
	case "up", "k":
		if m.offset > 0 {
			m.offset--
		}
	case "down", "j":
		m.offset++
	}
	return m, nil
}

type entry struct {
	label string
	keys  string
}

func (m Model) leftEntries() []entry {
	k := m.keys
	return []entry{
		{"", ""},
		{"── Navigation ──", ""},
		{"Move up", fmtKeys(k.Up)},
		{"Move down", fmtKeys(k.Down)},
		{"Page up", fmtKeys(k.PageUp)},
		{"Page down", fmtKeys(k.PageDown)},
		{"Go to top", fmtKeys(k.Home)},
		{"Go to bottom", fmtKeys(k.End)},
		{"Go back", fmtKeys(k.GoBack)},
		{"Go to path", fmtKeys(k.GoTo)},
		{"Switch panel", fmtKeys(k.TogglePanel)},
		{"Swap panels", fmtKeys(k.SwapPanels)},
		{"Same dir", fmtKeys(k.SameDir)},
		{"", ""},
		{"── Selection ──", ""},
		{"Toggle select", fmtKeys(k.ToggleSelect)},
		{"Select up", fmtKeys(k.SelectUp)},
		{"Select down", fmtKeys(k.SelectDown)},
		{"Select group", fmtKeys(k.SelectGroup)},
		{"Deselect group", fmtKeys(k.DeselectGroup)},
		{"Invert selection", fmtKeys(k.InvertSelection)},
	}
}

func (m Model) rightEntries() []entry {
	k := m.keys
	return []entry{
		{"", ""},
		{"── File Operations ──", ""},
		{"View file", fmtKeys(k.View)},
		{"Edit file", fmtKeys(k.Edit)},
		{"Quick view", fmtKeys(k.QuickView)},
		{"Copy", fmtKeys(k.Copy)},
		{"Move", fmtKeys(k.Move)},
		{"Delete", fmtKeys(k.Delete)},
		{"Make directory", fmtKeys(k.Mkdir)},
		{"Rename", fmtKeys(k.Rename)},
		{"Copy path", fmtKeys(k.CopyPath)},
		{"", ""},
		{"── Tools ──", ""},
		{"Toggle hidden files", fmtKeys(k.ToggleHidden)},
		{"Fuzzy find", fmtKeys(k.FuzzyFind)},
		{"Bookmarks", fmtKeys(k.Bookmarks)},
		{"SSH servers", fmtKeys(k.Servers)},
		{"Quick search", fmtKeys(k.QuickSearch)},
		{"Theme picker", fmtKeys(k.ThemePicker)},
		{"Run command", fmtKeys(k.CmdExec)},
		{"Refresh folder", fmtKeys(k.Refresh)},
		{"Terminal", fmtKeys(k.Terminal)},
		{"Help", fmtKeys(k.Help)},
		{"Quit", fmtKeys(k.Quit)},
		{"", ""},
		{"── Tabs ──", ""},
		{"Tab list", fmtKeys(k.Tabs)},
		{"  · new tab: n", ""},
		{"  · close tab: d", ""},
		{"  · move: j/k", ""},
		{"  · filter: f, then type", ""},
		{"  · jump to tab: 0-9", ""},
		{"  · switch tab: Enter", ""},
	}
}

func fmtKeys(keys config.StringOrList) string {
	var parts []string
	for _, k := range keys {
		parts = append(parts, formatKey(k))
	}
	return strings.Join(parts, ", ")
}

func formatKey(k string) string {
	if len(k) > 1 && k[0] == 'f' && k[1] >= '0' && k[1] <= '9' {
		if n, err := strconv.Atoi(k[1:]); err == nil && n >= 13 && n <= 20 {
			return fmt.Sprintf("Shift-F%d", n-12)
		}
		return "F" + k[1:]
	}
	if strings.HasPrefix(k, "ctrl+") {
		return "Ctrl-" + strings.ToUpper(k[5:])
	}
	if strings.HasPrefix(k, "shift+") {
		return "Shift-" + strings.ToUpper(k[6:])
	}
	if strings.HasPrefix(k, "alt+") {
		return "Alt-" + strings.ToUpper(k[4:])
	}
	return k
}

// renderColumn renders a list of entries into fixed-width styled lines.
func renderColumn(entries []entry, colW int, bgStyle, headStyle, keyStyle, dimStyle lipgloss.Style) []string {
	var lines []string
	for _, e := range entries {
		if e.label == "" && e.keys == "" {
			lines = append(lines, bgStyle.Render(strings.Repeat(" ", colW)))
			continue
		}
		if e.keys == "" {
			line := headStyle.Render(" " + e.label)
			lineW := lipgloss.Width(line)
			if lineW < colW {
				line += bgStyle.Render(strings.Repeat(" ", colW-lineW))
			}
			lines = append(lines, line)
			continue
		}
		keysStr := keyStyle.Render(e.keys)
		keysWidth := lipgloss.Width(keysStr)
		labelWidth := colW - keysWidth - 2
		if labelWidth < 1 {
			labelWidth = 1
		}
		label := " " + e.label
		if ansi.StringWidth(label) > labelWidth+1 {
			label = ansi.Truncate(label, labelWidth+1, "")
		}
		line := dimStyle.Render(label) + keysStr + bgStyle.Render(" ")
		lineW := lipgloss.Width(line)
		if lineW < colW {
			line += bgStyle.Render(strings.Repeat(" ", colW-lineW))
		}
		lines = append(lines, line)
	}
	return lines
}

// View renders the help overlay.
func (m Model) View(th theme.Theme, screenWidth, screenHeight int) string {
	boxW, boxH := m.BoxSize(screenWidth, screenHeight)
	innerW := boxW - 2

	bg := lipgloss.Color("#1e1e2e")
	fg := lipgloss.Color("#cdd6f4")
	subtle := lipgloss.Color("#a6adc8")
	accent := lipgloss.Color("#89b4fa")
	heading := lipgloss.Color("#f9e2af")

	bgStyle := lipgloss.NewStyle().Background(bg).Foreground(fg)
	headStyle := lipgloss.NewStyle().Background(bg).Foreground(heading).Bold(true)
	keyStyle := lipgloss.NewStyle().Background(bg).Foreground(accent)
	dimStyle := lipgloss.NewStyle().Background(bg).Foreground(subtle)

	var contentLines []string

	// App info (full width)
	titleLine := bgStyle.Render(" Midday Commander (mdc) " + m.version)
	titleWidth := lipgloss.Width(titleLine)
	if titleWidth < innerW {
		titleLine += bgStyle.Render(strings.Repeat(" ", innerW-titleWidth))
	}
	contentLines = append(contentLines, titleLine)

	verLine := dimStyle.Render(" A modern dual-panel file manager")
	verWidth := lipgloss.Width(verLine)
	if verWidth < innerW {
		verLine += dimStyle.Render(strings.Repeat(" ", innerW-verWidth))
	}
	contentLines = append(contentLines, verLine)

	// Two-column keybindings
	colW := innerW / 2
	leftCol := renderColumn(m.leftEntries(), colW, bgStyle, headStyle, keyStyle, dimStyle)
	rightCol := renderColumn(m.rightEntries(), innerW-colW, bgStyle, headStyle, keyStyle, dimStyle)

	rows := len(leftCol)
	if len(rightCol) > rows {
		rows = len(rightCol)
	}

	// Scrolling support for small screens
	maxVisible := boxH - 4 // borders(2) + footer(1) + header lines
	maxVisible -= len(contentLines)
	if m.offset > rows-maxVisible {
		m.offset = rows - maxVisible
	}
	if m.offset < 0 {
		m.offset = 0
	}
	end := m.offset + maxVisible
	if end > rows {
		end = rows
	}
	scrollable := rows > maxVisible

	blankLeft := bgStyle.Render(strings.Repeat(" ", colW))
	blankRight := bgStyle.Render(strings.Repeat(" ", innerW-colW))
	for i := m.offset; i < end; i++ {
		left := blankLeft
		right := blankRight
		if i < len(leftCol) {
			left = leftCol[i]
		}
		if i < len(rightCol) {
			right = rightCol[i]
		}
		contentLines = append(contentLines, left+right)
	}

	// Footer
	footerKeyStyle := lipgloss.NewStyle().Background(bg).Foreground(accent).Bold(true)
	footer := footerKeyStyle.Render(" Esc") + dimStyle.Render(":Close")
	if scrollable {
		footer += dimStyle.Render("  ") +
			footerKeyStyle.Render("↑↓") + dimStyle.Render(":Scroll")
	}
	footerWidth := lipgloss.Width(footer)
	if footerWidth < innerW {
		footer += dimStyle.Render(strings.Repeat(" ", innerW-footerWidth))
	}

	return overlay.RenderBox("Help", contentLines, footer, boxW, boxH,
		accent, bg, accent)
}
