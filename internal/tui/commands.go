package tui

import (
	"context"
	"os/exec"

	"github.com/andrewnageh/fast-mind/internal/config"
	"github.com/andrewnageh/fast-mind/internal/conversation"
	"github.com/andrewnageh/fast-mind/internal/ollama"
	"github.com/andrewnageh/fast-mind/internal/title"

	tea "github.com/charmbracelet/bubbletea"
)

type (
	chunkMsg  struct{ s string }
	doneMsg   struct{ full string }
	titleMsg  struct{ title string }
	savedMsg  struct{ path string }
	errMsg    struct{ err error }
	editedMsg struct{ err error }
	picksMsg  struct{ entries []conversation.Entry }
	loadedMsg struct {
		conv *conversation.Conversation
		path string
	}
)

// startStream kicks off a streaming chat request. The goroutine pushes
// chunkMsg / doneMsg / errMsg back to the program via Send.
func (m *Model) startStream() tea.Cmd {
	snapshot := make([]ollama.Message, len(m.conv.Messages))
	copy(snapshot, m.conv.Messages)
	model := m.currentModel()
	client := m.client
	p := m.program
	return func() tea.Msg {
		go func() {
			full, err := client.StreamChat(context.Background(), model, snapshot, func(c string) {
				p.Send(chunkMsg{s: c})
			})
			if err != nil {
				p.Send(errMsg{err: err})
				return
			}
			p.Send(doneMsg{full: full})
		}()
		return nil
	}
}

// generateTitle asks the FIRST model in the list for a short slug derived from
// the first user message. Runs asynchronously; if it fails we silently keep
// the timestamp-only filename.
func (m *Model) generateTitle() tea.Cmd {
	first := m.conv.FirstUserMessage()
	if first == "" {
		return nil
	}
	firstModel := m.cfg.Models[0]
	client := m.client
	return func() tea.Msg {
		t, err := title.Generate(context.Background(), client, firstModel, first)
		if err != nil || t == "" {
			return nil
		}
		return titleMsg{title: t}
	}
}

func (m *Model) persistConv() tea.Cmd {
	oldPath := m.savedPath
	conv := m.conv
	return func() tea.Msg {
		p, err := conv.Save(oldPath)
		if err != nil {
			return errMsg{err: err}
		}
		return savedMsg{path: p}
	}
}

// handleEscape: with an active conversation, open the saved file in nvim;
// otherwise quit. If the title hasn't arrived yet we persist synchronously
// so nvim has something concrete to open.
func (m *Model) handleEscape() tea.Cmd {
	if len(m.conv.Messages) == 0 {
		return tea.Quit
	}
	path := m.savedPath
	if path == "" {
		p, err := m.conv.Save("")
		if err != nil {
			m.err = err
			return nil
		}
		m.savedPath = p
		path = p
	}
	cmd := exec.Command("nvim", path)
	return tea.ExecProcess(cmd, func(err error) tea.Msg {
		return editedMsg{err: err}
	})
}

// openPicker scans the conversation dir for transcripts. The resulting
// picksMsg flips the model into picker mode in Update.
func (m *Model) openPicker() tea.Cmd {
	dir := m.cfg.ConvDir
	return func() tea.Msg {
		entries, err := conversation.List(dir)
		if err != nil {
			return errMsg{err: err}
		}
		return picksMsg{entries: entries}
	}
}

// openPicked loads the highlighted transcript. The Conversation it produces
// will keep writing to the same file, so resumed chats append in place
// instead of forking a new YYYY-MM-DD-HHMMSS file.
func (m *Model) openPicked() tea.Cmd {
	if len(m.pickerEntries) == 0 {
		return nil
	}
	path := m.pickerEntries[m.pickerIdx].Path
	return func() tea.Msg {
		conv, err := conversation.Load(path)
		if err != nil {
			return errMsg{err: err}
		}
		return loadedMsg{conv: conv, path: path}
	}
}

func (m *Model) cycleModel() {
	m.currentIdx = (m.currentIdx + 1) % len(m.cfg.Models)
	picked := m.currentModel()
	m.statusLine = "model → " + picked
	// Persist so the next launch starts on this model.
	if err := config.SetDefaultModel(m.cfgPath, picked); err != nil {
		m.statusLine += " (persist failed: " + err.Error() + ")"
	}
}
