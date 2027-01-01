package client_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/arielsrv/go-typed-client/internal/httpx"

	"github.com/arielsrv/go-typed-client/client"
)

type createReq struct {
	Name string `json:"name"`
}

func newServer(t *testing.T, h http.HandlerFunc) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return srv
}

func TestGetMethod(t *testing.T) {
	t.Parallel()

	srv := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/users/1" {
			t.Errorf("got %s %s, want GET /users/1", r.Method, r.URL.Path)
		}
		if got, want := r.Header.Get(httpx.HeaderAuthorization), httpx.BearerToken("x"); got != want {
			t.Errorf("Authorization = %q, want %q", got, want)
		}
		if got := r.Header.Get(httpx.HeaderAccept); got != httpx.MIMEApplicationJSON {
			t.Errorf("Accept = %q", got)
		}
		if got := r.Header.Get(httpx.HeaderContentType); got != "" {
			t.Errorf("GET sin body no debería mandar Content-Type, got %q", got)
		}
		io.WriteString(w, `{"id":1,"name":"Gopher"}`)
	})

	c := client.NewClient(srv.URL, client.WithBearerToken("x"))
	u, err := c.Get[userDTO](t.Context(), "/users/1")
	if err != nil {
		t.Fatal(err)
	}
	if u != (userDTO{ID: 1, Name: "Gopher"}) {
		t.Fatalf("user = %+v", u)
	}
}

func TestPost(t *testing.T) {
	t.Parallel()

	srv := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if got := r.Header.Get(httpx.HeaderContentType); got != httpx.MIMEApplicationJSON {
			t.Errorf("Content-Type = %q", got)
		}
		var req createReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("decode body: %v", err)
		}
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(userDTO{ID: 7, Name: req.Name})
	})

	c := client.NewClient(srv.URL)
	u, err := c.Post[userDTO](t.Context(), "/users", createReq{Name: "Ana"})
	if err != nil {
		t.Fatal(err)
	}
	if u != (userDTO{ID: 7, Name: "Ana"}) {
		t.Fatalf("user = %+v", u)
	}
}

func TestPostMarshalError(t *testing.T) {
	t.Parallel()

	c := client.NewClient("http://unused")
	u, err := c.Post[userDTO](t.Context(), "/users", make(chan int)) // chan no se puede serializar
	if err == nil || !strings.Contains(err.Error(), "marshal request") {
		t.Fatalf("err = %v, want marshal error", err)
	}
	if u != (userDTO{}) {
		t.Fatalf("en error debería devolver el zero value, got %+v", u)
	}
}

func TestErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		handler http.HandlerFunc
		baseURL string // si está vacío se usa el del servidor
		opts    []client.Option
		wantSub string
	}{
		{
			name:    "status no 2xx",
			handler: func(w http.ResponseWriter, _ *http.Request) { http.Error(w, "nope", http.StatusNotFound) },
			wantSub: fmt.Sprintf("api error: status %d: nope", http.StatusNotFound),
		},
		{
			name:    "JSON inválido",
			handler: func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "{not json") },
			wantSub: "decode response",
		},
		{
			name:    "URL inválida",
			baseURL: "http://\x7f",
			wantSub: "new request",
		},
		{
			name:    "falla de transporte",
			opts:    []client.Option{client.WithHTTPClient(&http.Client{Transport: failingTransport{}})},
			wantSub: "GET /x: ",
		},
		{
			name: "timeout",
			handler: func(_ http.ResponseWriter, r *http.Request) {
				<-r.Context().Done() // no responde hasta que el cliente corta
			},
			opts:    []client.Option{client.WithTimeout(20 * time.Millisecond)},
			wantSub: "Client.Timeout exceeded",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			baseURL := tt.baseURL
			if baseURL == "" {
				h := tt.handler
				if h == nil {
					h = func(http.ResponseWriter, *http.Request) {}
				}
				baseURL = newServer(t, h).URL
			}

			c := client.NewClient(baseURL, tt.opts...)
			u, err := c.Get[userDTO](t.Context(), "/x")
			if err == nil || !strings.Contains(err.Error(), tt.wantSub) {
				t.Fatalf("err = %v, want containing %q", err, tt.wantSub)
			}
			if u != (userDTO{}) {
				t.Fatalf("en error debería devolver el zero value, got %+v", u)
			}
		})
	}
}

func TestAPIErrorIsTyped(t *testing.T) {
	t.Parallel()

	srv := newServer(t, func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	})

	_, err := client.NewClient(srv.URL).Post[userDTO](t.Context(), "/users", createReq{})
	apiErr, ok := errors.AsType[*client.APIError](err)
	if !ok {
		t.Fatalf("err = %v, want *APIError", err)
	}
	if apiErr.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status = %d", apiErr.StatusCode)
	}
}

type failingTransport struct{}

func (failingTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("conexión rechazada")
}
