package httpx_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/arielsrv/go-typed-client/internal/httpx"
)

func TestBearerToken(t *testing.T) {
	t.Parallel()

	require.Equal(t, "Bearer abc", httpx.BearerToken("abc"))
}

func TestIsSuccess(t *testing.T) {
	t.Parallel()

	tests := []struct {
		code int
		want bool
	}{
		{http.StatusContinue, false},
		{http.StatusOK, true},
		{http.StatusNoContent, true},
		{http.StatusIMUsed, true}, // 226, el último 2xx definido
		{http.StatusMultipleChoices, false},
		{http.StatusNotFound, false},
		{http.StatusInternalServerError, false},
	}
	for _, tt := range tests {
		require.Equal(t, tt.want, httpx.IsSuccess(tt.code), "status %d", tt.code)
	}
}
