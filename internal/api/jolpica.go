package api

import "net/http"

type Client struct {
	BaseURL string
	Client  *http.Client
}

func NewClient() *Client {
	return &Client{
		BaseURL: "https://api.jolpi.ca/ergast/f1",
		Client:  &http.Client{},
	}
}
