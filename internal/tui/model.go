package tui

import (
	"github.com/andrewnageh/fast-mind/internal/config"
	"github.com/andrewnageh/fast-mind/internal/conversation"
	"github.com/andrewnageh/fast-mind/internal/ollama"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/glamour"
)

// Model owns all TUI state. Bubble Tea calls Init / Update / View on it.
type Model struct {
	cfg        config.Config
	cfgPath    string
	client     *ollama.Client
	conv       *conversation.Conversation
	currentIdx int
	input      textinput.Model
	viewport   viewport.Model
	renderer   *glamour.TermRenderer
	streaming  string
	loading    bool
	statusLine string
	savedPath  string
	err        error
	width      int
	height     int
	program    *tea.Program

	startInPicker bool
	pickerMode    bool
	pickerEntries []conversation.Entry
	pickerIdx     int
}

func NewModel(cfg config.Config, cfgPath string) (*Model, error) {
	ti := textinput.New()
	ti.Placeholder = "type a message"
	ti.Prompt = "🙋 human: "
	ti.Focus()
	ti.CharLimit = 0

	vp := viewport.New(80, 20)
	vp.SetContent("")

	// Empty cfg.Style → bundled style with hashtag prefixes stripped.
	// Non-empty → look up the named Glamour style.
	var styleOpt glamour.TermRendererOption
	if cfg.Style != "" {
		styleOpt = glamour.WithStandardStyle(cfg.Style)
	} else {
		styleOpt = glamour.WithStyles(fastMindStyle())
	}
	rd, err := glamour.NewTermRenderer(
		styleOpt,
		glamour.WithWordWrap(78),
	)
	if err != nil {
		return nil, err
	}

	// Start on cfg.DefaultModel if it's in the resolved list; otherwise the
	// first model. (Tab updates and persists default_model.)
	currentIdx := 0
	if cfg.DefaultModel != "" {
		for i, name := range cfg.Models {
			if name == cfg.DefaultModel {
				currentIdx = i
				break
			}
		}
	}

	return &Model{
		cfg:        cfg,
		cfgPath:    cfgPath,
		client:     ollama.New(cfg.Host),
		conv:       conversation.New(cfg.ConvDir),
		currentIdx: currentIdx,
		input:      ti,
		viewport:   vp,
		renderer:   rd,
	}, nil
}

func (m *Model) Init() tea.Cmd {
	if m.startInPicker {
		return tea.Batch(textinput.Blink, m.openPicker())
	}
	return textinput.Blink
}

// SetProgram wires the Bubble Tea program into the model so background
// goroutines can push messages via program.Send.
func (m *Model) SetProgram(p *tea.Program) { m.program = p }

// StartInPicker tells Init to open the resume picker before the user has
// typed anything — used by the `fastmind resume` subcommand.
func (m *Model) StartInPicker() { m.startInPicker = true }

func (m *Model) currentModel() string { return m.cfg.Models[m.currentIdx] }
