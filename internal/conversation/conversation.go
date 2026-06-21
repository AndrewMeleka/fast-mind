package conversation

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/andrewnageh/fast-mind/internal/ollama"
)

const (
	humanHeader = "## 🙋 human"
	botHeader   = "## 🤖 computer"
)

// stampRe matches a transcript filename stem: a 17-char timestamp, optionally
// followed by a `-<slug>` tail. Used by both Load and List to recover Stamp
// and Title from disk so resumed conversations keep writing to the same file.
var stampRe = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2}-\d{6})(?:-(.+))?$`)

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
		header := botHeader
		if m.Role == "user" {
			header = humanHeader
		}
		fmt.Fprintf(&b, "%s\n\n%s\n\n", header, m.Content)
	}
	return b.String()
}

// Entry is one transcript discovered by List — enough metadata for the
// resume picker to render and sort without re-reading file contents.
type Entry struct {
	Path  string
	Stamp string
	Title string
	Mod   time.Time
}

// List enumerates *.md transcripts under dir, newest first by mtime, so the
// resume picker shows the most recently touched conversations on top.
func List(dir string) ([]Entry, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []Entry
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".md" {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		stamp, title := parseStem(strings.TrimSuffix(e.Name(), ".md"))
		out = append(out, Entry{
			Path:  filepath.Join(dir, e.Name()),
			Stamp: stamp,
			Title: title,
			Mod:   info.ModTime(),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Mod.After(out[j].Mod) })
	return out, nil
}

// Load parses a markdown transcript previously written by Save and returns a
// Conversation that will rewrite the *same* file on the next Save — Stamp and
// Title are recovered from the filename so Path() stays stable.
func Load(path string) (*Conversation, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	stamp, title := parseStem(strings.TrimSuffix(filepath.Base(abs), ".md"))
	return &Conversation{
		SaveDir:  filepath.Dir(abs),
		Stamp:    stamp,
		Title:    title,
		Messages: parseMessages(string(data)),
	}, nil
}

func parseStem(stem string) (stamp, title string) {
	if m := stampRe.FindStringSubmatch(stem); m != nil {
		return m[1], m[2]
	}
	return stem, ""
}

// parseMessages walks the markdown line-by-line, switching role on the exact
// human/computer headers Save emits. Anything before the first header is
// dropped (the leading `# title` block).
func parseMessages(body string) []ollama.Message {
	var (
		msgs []ollama.Message
		role string
		buf  []string
	)
	flush := func() {
		if role == "" {
			return
		}
		content := strings.Trim(strings.Join(buf, "\n"), "\n")
		msgs = append(msgs, ollama.Message{Role: role, Content: content})
		buf = buf[:0]
	}
	for _, line := range strings.Split(body, "\n") {
		switch line {
		case humanHeader:
			flush()
			role = "user"
			continue
		case botHeader:
			flush()
			role = "assistant"
			continue
		}
		if role != "" {
			buf = append(buf, line)
		}
	}
	flush()
	return msgs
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
