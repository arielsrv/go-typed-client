package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http/httptest"
	"os"

	"github.com/arielsrv/go-typed-client/client"
)

func main() {
	err := run(context.Background(), os.Stdout)
	if err != nil {
		log.Fatal(err)
	}
}

// run contiene el ejemplo; devolver error (en vez de [log.Fatal]) deja que los defer se ejecuten.
func run(ctx context.Context, out io.Writer) error {
	// Servidor falso para que el ejemplo corra sin red.
	srv := httptest.NewServer(fakeAPI())
	defer srv.Close()

	c := client.NewClient(srv.URL, client.WithHeader("Authorization", "Bearer demo"))

	// GET con tipo de respuesta UserDTO
	user, err := c.Get[UserDTO](ctx, "/users/1")
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "GET  /users/1 -> %+v\n", user)

	// Mismo método, otro tipo: []UserDTO
	users, err := c.Get[[]UserDTO](ctx, "/users")
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "GET  /users   -> %d usuarios\n", len(users))

	// POST: Req se infiere, Resp se indica
	created, err := c.Post[UserDTO](ctx, "/users", CreateUserRequest{Name: "Ana", Email: "ana@example.com"})
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "POST /users   -> %+v\n", created)

	// Error tipado
	_, err = c.Get[UserDTO](ctx, "/users/999")
	if apiErr, ok := errors.AsType[*client.APIError](err); ok {
		fmt.Fprintf(out, "GET  /users/999 -> status %d\n", apiErr.StatusCode)
	}
	return nil
}
