package client_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/arielsrv/go-typed-client/client"
)

// El mismo *Client se comparte entre goroutines en un servicio real: con -race
// este test falla si el cliente tiene estado mutable compartido sin sincronizar.
func TestClientIsSafeForConcurrentUse(t *testing.T) {
	t.Parallel()

	const goroutines = 50

	var hits atomic.Int64
	mux := http.NewServeMux()
	mux.HandleFunc("GET /users/{id}", func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		_ = json.NewEncoder(w).Encode(userDTO{ID: id, Name: "user-" + r.PathValue("id")})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	c := client.NewClient(srv.URL, client.WithBearerToken("x"))

	var wg sync.WaitGroup
	for i := range goroutines {
		wg.Go(func() {
			u, err := c.Get[userDTO](t.Context(), fmt.Sprintf("/users/%d", i))
			if assert.NoError(t, err) {
				assert.Equal(t, userDTO{ID: i, Name: fmt.Sprintf("user-%d", i)}, u)
			}
		})
	}
	wg.Wait()

	require.Equal(t, int64(goroutines), hits.Load())
}
