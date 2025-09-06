package http

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Response struct {
	StatusCode int
	Body       []byte
	Error      error
}

type Client interface {
	Get(url string) *Response
	Post(url string, contentType string, body io.Reader) *Response
}

type client struct {
	httpClient *http.Client
}

func NewClient() Client {
	return &client{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func NewClientWithTimeout(timeout time.Duration) Client {
	return &client{
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *client) Get(url string) *Response {
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return &Response{
			StatusCode: 500,
			Body:       nil,
			Error:      fmt.Errorf("failed to perform GET request: %w", err),
		}
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return &Response{
			StatusCode: resp.StatusCode,
			Body:       nil,
			Error:      fmt.Errorf("failed to read response body: %w", err),
		}
	}

	return &Response{
		StatusCode: resp.StatusCode,
		Body:       body,
		Error:      nil,
	}
}

func (c *client) Post(url string, contentType string, body io.Reader) *Response {
	resp, err := c.httpClient.Post(url, contentType, body)
	if err != nil {
		return &Response{
			StatusCode: 500,
			Body:       nil,
			Error:      fmt.Errorf("failed to perform POST request: %w", err),
		}
	}
	defer resp.Body.Close()

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return &Response{
			StatusCode: resp.StatusCode,
			Body:       nil,
			Error:      fmt.Errorf("failed to read response body: %w", err),
		}
	}

	return &Response{
		StatusCode: resp.StatusCode,
		Body:       responseBody,
		Error:      nil,
	}
}

func ParseErrorResponse(body []byte) (string, error) {
	var errorResponse struct {
		Error string `json:"error"`
	}

	if err := json.Unmarshal(body, &errorResponse); err != nil {
		return "", fmt.Errorf("failed to parse error response: %w", err)
	}

	return errorResponse.Error, nil
}
