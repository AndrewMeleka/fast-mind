package ollama

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Client struct {
	Host string
	HTTP *http.Client
}

func New(host string) *Client {
	return &Client{
		Host: strings.TrimRight(host, "/"),
		HTTP: &http.Client{},
	}
}

type chatRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
	Stream   bool      `json:"stream"`
}

type chatResponse struct {
	Message Message `json:"message"`
	Done    bool    `json:"done"`
}

// StreamChat sends a chat request and invokes onChunk for each delta as it
// arrives. The full accumulated reply is returned once the server reports
// done=true. onChunk may be nil for one-shot calls.
func (c *Client) StreamChat(
	ctx context.Context,
	model string,
	messages []Message,
	onChunk func(string),
) (string, error) {
	body, err := json.Marshal(chatRequest{Model: model, Messages: messages, Stream: true})
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Host+"/api/chat", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("ollama status %d", resp.StatusCode)
	}

	var collected strings.Builder
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var cr chatResponse
		if err := json.Unmarshal([]byte(line), &cr); err != nil {
			continue
		}
		if cr.Message.Content != "" {
			collected.WriteString(cr.Message.Content)
			if onChunk != nil {
				onChunk(cr.Message.Content)
			}
		}
		if cr.Done {
			break
		}
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	return collected.String(), nil
}

// Chat is a non-streaming convenience wrapper that returns the full reply.
func (c *Client) Chat(ctx context.Context, model string, messages []Message) (string, error) {
	return c.StreamChat(ctx, model, messages, nil)
}

type tagsResponse struct {
	Models []struct {
		Name string `json:"name"`
	} `json:"models"`
}

// ListModels returns the names of every model installed on the host, via
// Ollama's /api/tags endpoint.
func (c *Client) ListModels(ctx context.Context) ([]string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.Host+"/api/tags", nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ollama tags status %d", resp.StatusCode)
	}
	var tr tagsResponse
	if err := json.NewDecoder(resp.Body).Decode(&tr); err != nil {
		return nil, err
	}
	names := make([]string, 0, len(tr.Models))
	for _, m := range tr.Models {
		if m.Name != "" {
			names = append(names, m.Name)
		}
	}
	return names, nil
}
