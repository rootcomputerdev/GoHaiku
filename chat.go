package gohaiku

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
)

var (
	ErrEmptyReply      = errors.New("empty reply")
	ErrNonJSONResponse = errors.New("non-json response")
)

type HTTPError struct {
	Status int
	Body   string
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("http %d: %s", e.Status, e.Body)
}

type chatRequest struct {
	History []Message `json:"history"`
	Options
	Client string `json:"client,omitempty"`
}

var thinkRE = regexp.MustCompile(`(?s)<think>.*?</think>`)

func stripThink(s string) string {
	return thinkRE.ReplaceAllString(s, "")
}

func (c *Client) Chat(ctx context.Context, model Model, messages []Message, opts Options) (*ChatResponse, error) {
	payload := chatRequest{
		History: messages,
		Options: opts,
		Client:  c.clientName,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%s/%s.php", c.baseURL, model)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		url,
		bytes.NewReader(body),
	)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &HTTPError{
			Status: resp.StatusCode,
			Body:   string(raw),
		}
	}

	var data map[string]any
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, ErrNonJSONResponse
	}

	text := ""
	if v, ok := data["reply"].(string); ok {
		text = v
	} else if v, ok := data["text"].(string); ok {
		text = v
	}

	text = stripThink(text)

	if text == "" {
		return nil, ErrEmptyReply
	}

	delete(data, "reply")
	delete(data, "text")

	return &ChatResponse{
		Text:     text,
		Metadata: data,
	}, nil
}

func (c *Client) Generate(ctx context.Context, model Model, prompt string) (string, error) {
	resp, err := c.Chat(ctx, model, []Message{User(prompt)}, Balanced())
	if err != nil {
		return "", err
	}

	return resp.Text, nil
}
