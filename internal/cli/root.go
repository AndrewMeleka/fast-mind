package cli

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/andrewnageh/fast-mind/internal/config"
	"github.com/andrewnageh/fast-mind/internal/ollama"
	"github.com/andrewnageh/fast-mind/internal/tui"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
)

var flagConvDir string

var rootCmd = &cobra.Command{
	Use:   "fastmind",
	Short: "Multi-turn chat against a remote Ollama instance",
	Long: "fastmind is a TUI for chatting with a configured Ollama host.\n" +
		"Settings live in ~/.config/fastmind/fastmind.conf (auto-created on first run).\n" +
		"Tab cycles between the configured models and persists default_model.\n" +
		"Ctrl-R resumes a saved transcript; Esc opens the current one in nvim.\n",
	SilenceUsage: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runTUI(false)
	},
}

func SetVersion(version, commit, date string) {
	rootCmd.Version = version
	rootCmd.SetVersionTemplate(
		fmt.Sprintf("fastmind {{.Version}}\ncommit: %s\nbuilt:  %s\n", commit, date),
	)
}

var resumeCmd = &cobra.Command{
	Use:          "resume",
	Short:        "Pick a saved transcript and continue chatting in it",
	SilenceUsage: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runTUI(true)
	},
}

func runTUI(startInPicker bool) error {
	cfgPath, err := config.Path()
	if err != nil {
		return fmt.Errorf("locate config dir: %w", err)
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return fmt.Errorf("load %s: %w", cfgPath, err)
	}
	cfg.ConvDir = flagConvDir

	if len(cfg.Models) == 0 {
		client := ollama.New(cfg.Host)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		models, err := client.ListModels(ctx)
		if err != nil {
			return fmt.Errorf("list models from %s: %w\n(hint: pin a 'models=…' line in %s)", cfg.Host, err, cfgPath)
		}
		if len(models) == 0 {
			return fmt.Errorf("no models on %s; pin some via 'models=' in %s", cfg.Host, cfgPath)
		}
		cfg.Models = models
	}

	m, err := tui.NewModel(cfg, cfgPath)
	if err != nil {
		return err
	}
	if startInPicker {
		m.StartInPicker()
	}
	p := tea.NewProgram(m, tea.WithAltScreen())
	m.SetProgram(p)
	if _, err := p.Run(); err != nil {
		return fmt.Errorf("tui: %w", err)
	}
	return nil
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&flagConvDir, "conversation-dir", "c", "./fastmind",
		"directory for saved transcripts (default: ./fastmind under the current working directory)")
	rootCmd.AddCommand(resumeCmd)
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		// In a tmux popup the window closes the instant we exit, so wait
		// for a keypress when stdin is a tty so the user can read what failed.
		if fi, statErr := os.Stdin.Stat(); statErr == nil && fi.Mode()&os.ModeCharDevice != 0 {
			fmt.Fprint(os.Stderr, "\npress any key to close…")
			var b [1]byte
			_, _ = os.Stdin.Read(b[:])
			fmt.Fprintln(os.Stderr)
		}
		os.Exit(1)
	}
}
