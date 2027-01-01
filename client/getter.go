package client

import (
	"context"
	"net/http"
)

// Getter es la interfaz mockeable del cliente. No es genérica: los métodos
// genéricos no pueden formar parte de una interfaz ni implementarla.
// Para usarla de forma tipada está la función Get[T].
type Getter interface {
	GetInto(ctx context.Context, path string, out any) error
}

var _ Getter = (*Client)(nil)

// GetInto hace un GET y decodifica la respuesta JSON en out,
// que tiene que ser un puntero no nil.
func (c *Client) GetInto(ctx context.Context, path string, out any) error {
	return c.doInto(ctx, http.MethodGet, path, nil, out)
}

// Get es la versión tipada sobre cualquier Getter (el *Client real o un mock).
//
//	user, err := client.Get[UserDTO](ctx, g, "/users/1")
func Get[T any](ctx context.Context, g Getter, path string) (T, error) {
	var out T
	if err := g.GetInto(ctx, path, &out); err != nil {
		var zero T
		return zero, err
	}
	return out, nil
}
