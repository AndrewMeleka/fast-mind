package tui

import (
	"fmt"
	"strings"

	"github.com/andrewnageh/fast-mind/internal/conversation"
	"github.com/charmbracelet/lipgloss"
)

var (
	dim      = lipgloss.NewStyle().Faint(true)
	bold     = lipgloss.NewStyle().Bold(true)
	humanTag = lipgloss.NewStyle().Foreground(lipgloss.Color("6")).Bold(true)
	botTag   = lipgloss.NewStyle().Foreground(lipgloss.Color("5")).Bold(true)
	modelTag = lipgloss.NewStyle().Foreground(lipgloss.Color("3")).Bold(true)
	errStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
)

func (m *Model) View() string {
	if m.pickerMode {
		return m.viewPicker()
	}

	var b strings.Builder

	b.WriteString(bold.Render("fast-mind"))
	b.WriteString(" ")
	b.WriteString(dim.Render("@ " + m.cfg.Host))
	b.WriteString("\n")

	status := modelTag.Render(m.currentModel()) + dim.Render(" — Tab cycles · Esc opens in nvim · blank line exits")
	if m.statusLine != "" {
		status += dim.Render(" · ") + m.statusLine
	}
	if m.savedPath != "" {
		status += dim.Render(" · saved → " + m.savedPath)
	}
	b.WriteString(status)
	b.WriteString("\n")

	if m.err != nil {
		b.WriteString(errStyle.Render("error: " + m.err.Error()))
		b.WriteString("\n")
	}

	b.WriteString(m.viewport.View())
	b.WriteString("\n")
	b.WriteString(m.input.View())
	return b.String()
}

func (m *Model) refreshViewport() {
	var b strings.Builder
	for _, msg := range m.conv.Messages {
		if msg.Role == "user" {
			b.WriteString(humanTag.Render("🙋 human"))
			b.WriteString("\n")
			b.WriteString(msg.Content)
			b.WriteString("\n\n")
			continue
		}
		b.WriteString(botTag.Render("🤖 computer"))
		b.WriteString("\n")
		if rendered, err := m.renderer.Render(msg.Content); err == nil {
			b.WriteString(strings.TrimRight(rendered, "\n"))
		} else {
			b.WriteString(msg.Content)
		}
		b.WriteString("\n\n")
	}
	if m.streaming != "" {
		b.WriteString(botTag.Render("🤖 computer"))
		b.WriteString("\n")
		if rendered, err := m.renderer.Render(m.streaming); err == nil {
			b.WriteString(strings.TrimRight(rendered, "\n"))
		} else {
			b.WriteString(m.streaming)
		}
		b.WriteString("\n\n")
	} else if m.loading {
		b.WriteString(botTag.Render("🤖 computer"))
		b.WriteString(" ")
		b.WriteString(dim.Render("thinking…"))
		b.WriteString("\n\n")
	}
	m.viewport.SetContent(b.String())
	m.viewport.GotoBottom()
}

func (m *Model) viewPicker() string {
	var b strings.Builder
	b.WriteString(bold.Render("fast-mind"))
	b.WriteString(" ")
	b.WriteString(dim.Render("@ " + m.cfg.Host))
	b.WriteString("\n")
	b.WriteString(dim.Render("resume — ↑/↓ pick · Enter open · Esc back"))
	b.WriteString("\n\n")

	if len(m.pickerEntries) == 0 {
		b.WriteString(dim.Render("no transcripts in " + m.cfg.ConvDir))
		return b.String()
	}

	// Reserve 4 header rows; clamp to a minimum so the picker is usable
	// even before the first WindowSizeMsg arrives.
	rows := m.height - 4
	if rows < 5 {
		rows = 5
	}
	start := 0
	if m.pickerIdx >= rows {
		start = m.pickerIdx - rows + 1
	}
	end := start + rows
	if end > len(m.pickerEntries) {
		end = len(m.pickerEntries)
	}
	for i := start; i < end; i++ {
		line := formatPickerLine(m.pickerEntries[i])
		if i == m.pickerIdx {
			b.WriteString(humanTag.Render("› " + line))
		} else {
			b.WriteString("  " + line)
		}
		b.WriteString("\n")
	}
	return b.String()
}

func formatPickerLine(e conversation.Entry) string {
	title := e.Title
	if title == "" {
		title = dim.Render("(untitled)")
	}
	return fmt.Sprintf("%s  %s", e.Mod.Format("2006-01-02 15:04"), title)
}

func (m *Model) layout() {
	headerRows := 3
	if m.err != nil {
		headerRows++
	}
	vh := m.height - headerRows - 2
	if vh < 5 {
		vh = 5
	}
	m.viewport.Width = m.width
	m.viewport.Height = vh
	m.input.Width = m.width - 12
	if m.input.Width < 20 {
		m.input.Width = 20
	}
	m.refreshViewport()
}
