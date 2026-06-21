package tui

import (
	"path/filepath"

	"github.com/andrewnageh/fast-mind/internal/ollama"

	tea "github.com/charmbracelet/bubbletea"
)

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case picksMsg:
		m.pickerMode = true
		m.pickerEntries = msg.entries
		m.pickerIdx = 0
		m.err = nil
		return m, nil

	case loadedMsg:
		m.conv = msg.conv
		m.savedPath = msg.path
		m.pickerMode = false
		m.statusLine = "resumed " + filepath.Base(msg.path)
		m.refreshViewport()
		return m, nil
	}

	if m.pickerMode {
		return m.updatePicker(msg)
	}

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.layout()
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "ctrl+r":
			return m, m.openPicker()
		case "tab":
			m.cycleModel()
			return m, nil
		case "esc":
			return m, m.handleEscape()
		case "enter":
			if m.loading {
				return m, nil
			}
			v := m.input.Value()
			if v == "" {
				return m, tea.Quit
			}
			m.input.SetValue("")
			m.conv.Append(ollama.Message{Role: "user", Content: v})
			m.streaming = ""
			m.loading = true
			m.statusLine = ""
			m.refreshViewport()
			return m, m.startStream()
		}

	case chunkMsg:
		m.streaming += msg.s
		m.refreshViewport()
		return m, nil

	case doneMsg:
		m.loading = false
		m.streaming = ""
		m.conv.Append(ollama.Message{Role: "assistant", Content: msg.full})
		m.refreshViewport()
		cmds := []tea.Cmd{m.persistConv()}
		if m.conv.Title == "" {
			cmds = append(cmds, m.generateTitle())
		}
		return m, tea.Batch(cmds...)

	case titleMsg:
		if msg.title != "" {
			m.conv.Title = msg.title
			return m, m.persistConv()
		}
		return m, nil

	case savedMsg:
		m.savedPath = msg.path
		return m, nil

	case errMsg:
		m.err = msg.err
		m.loading = false
		return m, nil

	case editedMsg:
		return m, nil
	}

	var cmds []tea.Cmd
	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	cmds = append(cmds, cmd)
	m.input, cmd = m.input.Update(msg)
	cmds = append(cmds, cmd)
	return m, tea.Batch(cmds...)
}

// updatePicker handles keypresses while the resume picker is open. WindowSize
// is forwarded to layout so the picker re-flows with the terminal.
func (m *Model) updatePicker(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.layout()
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "esc":
			m.pickerMode = false
			return m, nil
		case "up", "k":
			if m.pickerIdx > 0 {
				m.pickerIdx--
			}
			return m, nil
		case "down", "j":
			if m.pickerIdx < len(m.pickerEntries)-1 {
				m.pickerIdx++
			}
			return m, nil
		case "enter":
			return m, m.openPicked()
		}
	}
	return m, nil
}
