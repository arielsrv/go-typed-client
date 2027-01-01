package client_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/arielsrv/go-typed-client/client"
)

func TestUserNameWithMockery(t *testing.T) {
	t.Parallel()

	g := NewMockGetter(t) // al final del test verifica que se cumplieron las expectativas
	g.EXPECT().
		GetInto(mock.Anything, "/users/1", mock.Anything).
		RunAndReturn(func(_ context.Context, _ string, out any) error {
			// GetInto recibe un puntero: el mock tiene que escribir la respuesta ahí.
			u, ok := out.(*userDTO)
			require.True(t, ok, "out debería ser *userDTO, es %T", out)
			*u = userDTO{ID: 1, Name: "Gopher"}
			return nil
		}).
		Once()

	name, err := userName(t.Context(), g, "1")

	require.NoError(t, err)
	require.Equal(t, "Gopher", name)
}

func TestUserNameWithMockeryError(t *testing.T) {
	t.Parallel()

	g := NewMockGetter(t)
	g.EXPECT().
		GetInto(mock.Anything, "/users/999", mock.Anything).
		Return(&client.APIError{StatusCode: http.StatusNotFound, Body: "not found"}).
		Once()

	name, err := userName(t.Context(), g, "999")

	apiErr, ok := errors.AsType[*client.APIError](err)
	require.True(t, ok, "err = %v, want *client.APIError", err)
	require.Equal(t, http.StatusNotFound, apiErr.StatusCode)
	require.Empty(t, name)
}
