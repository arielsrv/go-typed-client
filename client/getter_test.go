package client_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/arielsrv/go-typed-client/client"
)

type userDTO struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// fakeGetter implementa client.Getter sin HTTP: responde JSON fijo por path.
type fakeGetter map[string]string

func (f fakeGetter) GetInto(_ context.Context, path string, out any) error {
	body, ok := f[path]
	if !ok {
		return &client.APIError{StatusCode: http.StatusNotFound, Body: "not found"}
	}
	return json.Unmarshal([]byte(body), out)
}

// Un servicio que depende de la interfaz, no del *Client concreto.
func userName(ctx context.Context, g client.Getter, id string) (string, error) {
	u, err := client.Get[userDTO](ctx, g, "/users/"+id)
	if err != nil {
		return "", err
	}
	return u.Name, nil
}

func TestUserNameWithFakeGetter(t *testing.T) {
	t.Parallel()

	g := fakeGetter{"/users/1": `{"id":1,"name":"Gopher"}`}

	name, err := userName(t.Context(), g, "1")
	if err != nil {
		t.Fatal(err)
	}
	if name != "Gopher" {
		t.Fatalf("name = %q, want %q", name, "Gopher")
	}

	_, err = userName(t.Context(), g, "999")
	apiErr, ok := errors.AsType[*client.APIError](err)
	if !ok || apiErr.StatusCode != http.StatusNotFound {
		t.Fatalf("err = %v, want APIError %d", err, http.StatusNotFound)
	}
}
