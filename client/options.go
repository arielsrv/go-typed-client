package client

import (
	"net/http"
	"time"

	"github.com/arielsrv/go-typed-client/internal/httpx"
)

type Option func(*Client)

func WithTimeout(d time.Duration) Option {
	return func(c *Client) { c.http.Timeout = d }
}

func WithHeader(key, value string) Option {
	return func(c *Client) { c.headers.Set(key, value) }
}

// WithBearerToken agrega el header Authorization: Bearer <token> a cada request.
func WithBearerToken(token string) Option {
	return WithHeader(httpx.HeaderAuthorization, httpx.BearerToken(token))
}

func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) { c.http = hc }
}
