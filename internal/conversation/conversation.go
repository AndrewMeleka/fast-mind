package conversation

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/andrewnageh/fast-mind/internal/ollama"
)

// Conversation holds the message history plus everything needed to compute
// and write the persisted markdown file.
type Conversation struct {
	Messages []ollama.Message
	SaveDir  string
	Stamp    string // YYYY-MM-DD-HHMMSS — set at construction, fixed for the session
	Title    string // slug from the title generator; empty until it arrives
}

func New(saveDir string) *Conversation {
	if abs, err := filepath.Abs(saveDir); err == nil {
		saveDir = abs
	}
	return &Conversation{
		SaveDir: saveDir,
		Stamp:   time.Now().Format("2006-01-02-150405"),
	}
}

func (c *Conversation) Append(msg ollama.Message) {
	c.Messages = append(c.Messages, msg)
}

// FirstUserMessage returns the first message from the human side, used to seed
// title generation. Returns "" when no user message exists yet.
func (c *Conversation) FirstUserMessage() string {
	for _, m := range c.Messages {
		if m.Role == "user" {
			return m.Content
		}
	}
	return ""
}

// Path returns the current save file path. Once Title is set it is included
// in the filename; before that the stamp alone is used.
func (c *Conversation) Path() string {
	name := c.Stamp
	if c.Title != "" {
		name = fmt.Sprintf("%s-%s", c.Stamp, c.Title)
	}
	return filepath.Join(c.SaveDir, name+".md")
}

// Save serialises the conversation as markdown and writes it. If oldPath is
// non-empty and differs from the new Path() (the title became available and
// shifted the filename), the old file is removed.
func (c *Conversation) Save(oldPath string) (string, error) {
	if err := os.MkdirAll(c.SaveDir, 0o755); err != nil {
		return "", err
	}
	path := c.Path()
	if err := os.WriteFile(path, []byte(c.Markdown()), 0o644); err != nil {
		return "", err
	}
	if oldPath != "" && oldPath != path {
		_ = os.Remove(oldPath)
	}
	return path, nil
}

// Markdown renders the conversation as a markdown document.
func (c *Conversation) Markdown() string {
	var b strings.Builder
	title := c.Title
	if title == "" {
		title = "Conversation " + c.Stamp
	}
	fmt.Fprintf(&b, "# %s\n\n", title)
	for _, m := range c.Messages {
		role := "🤖 computer"
		if m.Role == "user" {
			role = "🙋 human"
		}
		fmt.Fprintf(&b, "## %s\n\n%s\n\n", role, m.Content)
	}
	return b.String()
}

var slugStrip = regexp.MustCompile(`[^a-z0-9-]+`)

// Slugify turns "How do I fix it?" into "how-do-i-fix-it". Anything that
// isn't [a-z0-9-] is replaced; the result is trimmed and capped.
func Slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, " ", "-")
	s = slugStrip.ReplaceAllString(s, "")
	s = strings.Trim(s, "-")
	if len(s) > 50 {
		s = strings.TrimRight(s[:50], "-")
	}
	return s
}
