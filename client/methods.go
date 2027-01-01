package client

import (
	"context"
	"net/http"
)

// Get hace un GET y decodifica la respuesta JSON en T.
// Método genérico (Go 1.27): el tipo de respuesta se elige en cada llamada.
//
//	user, err := c.Get[UserDTO](ctx, "/users/1")
func (c *Client) Get[T any](ctx context.Context, path string) (T, error) {
	return Get[T](ctx, c, path)
}

// Post envía Req como JSON y decodifica la respuesta en Resp.
// Req se infiere del argumento; Resp hay que indicarlo:
//
//	created, err := c.Post[UserDTO](ctx, "/users", CreateUserRequest{...})
func (c *Client) Post[Resp, Req any](ctx context.Context, path string, body Req) (Resp, error) {
	var out Resp
	if err := c.doInto(ctx, http.MethodPost, path, body, &out); err != nil {
		var zero Resp
		return zero, err
	}
	return out, nil
}
