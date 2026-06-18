package title

import (
	"context"
	"strings"

	"github.com/andrewnageh/fast-mind/internal/conversation"
	"github.com/andrewnageh/fast-mind/internal/ollama"
)

const prompt = "Summarise the following question in 3 to 5 words for use as a filename. " +
	"Respond with the title only — no punctuation, no quotes, no preamble.\n\n"

// Generate asks the model for a short title for firstUserMsg and returns a
// filesystem-friendly slug. Returns ("", nil) when the model gives nothing
// usable so the caller can fall back to the timestamp-only filename.
func Generate(ctx context.Context, client *ollama.Client, model, firstUserMsg string) (string, error) {
	resp, err := client.Chat(ctx, model, []ollama.Message{
		{Role: "user", Content: prompt + firstUserMsg},
	})
	if err != nil {
		return "", err
	}
	resp = strings.TrimSpace(resp)
	if i := strings.IndexByte(resp, '\n'); i >= 0 {
		resp = resp[:i]
	}
	return conversation.Slugify(resp), nil
}
