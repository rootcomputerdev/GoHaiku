package gohaiku

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type Health struct {
	Raw map[string]any
}

func (c *Client) Health(ctx context.Context, model Model) (*Health, error) {
	url := fmt.Sprintf("%s/%s.php", c.baseURL, model)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		url,
		nil,
	)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var data map[string]any
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, ErrNonJSONResponse
	}

	return &Health{
		Raw: data,
	}, nil
}
