// Package client es un cliente HTTP/JSON tipado que usa los métodos genéricos de Go 1.27.
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"time"

	"github.com/arielsrv/go-typed-client/internal/httpx"
)

const (
	defaultTimeout = 10 * time.Second
	// maxErrorBody es cuánto del cuerpo de una respuesta de error se guarda en APIError.
	maxErrorBody = 4 << 10 // 4 KiB
)

type Client struct {
	baseURL string
	http    *http.Client
	headers http.Header
}

func NewClient(baseURL string, opts ...Option) *Client {
	c := &Client{
		baseURL: baseURL,
		http:    &http.Client{Timeout: defaultTimeout},
		headers: http.Header{},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// doInto es el núcleo no genérico: arma el request, lo envía y decodifica en out.
func (c *Client) doInto(ctx context.Context, method, path string, body, out any) error {
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal request: %w", err)
		}
		reader = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reader)
	if err != nil {
		return fmt.Errorf("new request: %w", err)
	}
	maps.Copy(req.Header, c.headers)
	req.Header.Set(httpx.HeaderAccept, httpx.MIMEApplicationJSON)
	if body != nil {
		req.Header.Set(httpx.HeaderContentType, httpx.MIMEApplicationJSON)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("%s %s: %w", method, path, err)
	}
	defer resp.Body.Close()

	if !httpx.IsSuccess(resp.StatusCode) {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBody))
		return &APIError{StatusCode: resp.StatusCode, Body: string(msg)}
	}

	err = json.NewDecoder(resp.Body).Decode(out)
	if err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}
