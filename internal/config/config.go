package config

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const (
	defaultHost       = "https://ollama.andrewnageh.com"
	defaultConvDirRel = "./fastmind"
)

// Config is fastmind's resolved runtime configuration. Host/Models/DefaultModel/Style
// come from ~/.config/fastmind/fastmind.conf; ConvDir comes from the
// --conversation-dir flag.
type Config struct {
	Host         string
	Models       []string // empty → caller should auto-discover via /api/tags
	DefaultModel string   // empty → caller should fall back to Models[0]
	Style        string   // empty → bundled custom style
	ConvDir      string
}

// Path returns ~/.config/fastmind/fastmind.conf.
func Path() (string, error) {
	cdir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(cdir, "fastmind", "fastmind.conf"), nil
}

// Load parses the config file. If the file doesn't exist a commented
// template is written to path and an empty config (with the default host)
// is returned.
func Load(path string) (Config, error) {
	cfg := Config{
		Host:    defaultHost,
		ConvDir: defaultConvDirRel,
	}
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		if werr := writeTemplate(path); werr != nil {
			return cfg, werr
		}
		return cfg, nil
	}
	if err != nil {
		return cfg, err
	}
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		eq := strings.IndexByte(line, '=')
		if eq <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:eq])
		val := strings.TrimSpace(line[eq+1:])
		switch key {
		case "ollama_host":
			if val != "" {
				cfg.Host = val
			}
		case "models":
			cfg.Models = parseList(val)
		case "default_model":
			cfg.DefaultModel = val
		case "style":
			cfg.Style = val
		}
	}
	return cfg, nil
}

// SetDefaultModel rewrites the default_model= line in path while preserving
// comments and other keys. If the key is missing it is appended.
func SetDefaultModel(path, model string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	lines := strings.Split(string(raw), "\n")
	for idx, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		eq := strings.IndexByte(trimmed, '=')
		if eq <= 0 {
			continue
		}
		if strings.TrimSpace(trimmed[:eq]) == "default_model" {
			lines[idx] = "default_model=" + model
			return os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o644)
		}
	}
	lines = append(lines, "default_model="+model)
	return os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o644)
}

func parseList(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

const template = `# fastmind config
# Auto-created on first launch; Tab inside the TUI rewrites default_model.

ollama_host=https://ollama.andrewnageh.com

# Pinned models for Tab cycle. Leave empty to auto-discover via /api/tags.
# Example: models=gpt-oss:20b,llama3.1:8b,gemma4:31b
models=

# Model the TUI starts on. Updated when you press Tab.
default_model=

# Glamour style: dark, light, dracula, ascii, notty.
# Leave empty for the bundled style (dark with hashtag-prefix stripped).
style=
`

func writeTemplate(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(template), 0o644)
}
