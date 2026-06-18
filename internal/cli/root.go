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
		"Esc opens the saved transcript in nvim.\n",
	SilenceUsage: true,
	RunE: func(cmd *cobra.Command, args []string) error {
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
		p := tea.NewProgram(m, tea.WithAltScreen())
		m.SetProgram(p)
		if _, err := p.Run(); err != nil {
			return fmt.Errorf("tui: %w", err)
		}
		return nil
	},
}

func init() {
	rootCmd.Flags().StringVarP(&flagConvDir, "conversation-dir", "c", "./fastmind",
		"directory for saved transcripts (default: ./fastmind under the current working directory)")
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
