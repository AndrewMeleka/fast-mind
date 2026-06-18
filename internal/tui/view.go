package tui

import (
	"strings"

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
