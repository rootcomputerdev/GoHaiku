package gohaiku

import (
	"net/http"
	"time"
)

type Client struct {
	httpClient *http.Client
	baseURL    string
	clientName string
}

func New() *Client {
	return &Client{
		httpClient: &http.Client{Timeout: 125 * time.Second},
		baseURL:    "https://chathaiku.com/api",
		clientName: "gohaiku",
	}
}
