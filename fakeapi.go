package main

import (
	"encoding/json"
	"net/http"

	"github.com/arielsrv/go-typed-client/internal/httpx"
)

// IDs de los usuarios de ejemplo.
const (
	gopherID = iota + 1
	anaID
	createdID
)

// fakeAPI simula el servidor para que el ejemplo corra sin red.
func fakeAPI() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /users", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, []UserDTO{
			{ID: gopherID, Name: "Gopher", Email: "gopher@example.com"},
			{ID: anaID, Name: "Ana", Email: "ana@example.com"},
		})
	})
	mux.HandleFunc("GET /users/1", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, UserDTO{ID: gopherID, Name: "Gopher", Email: "gopher@example.com"})
	})
	mux.HandleFunc("GET /users/999", func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
	})
	mux.HandleFunc("POST /users", func(w http.ResponseWriter, r *http.Request) {
		var req CreateUserRequest
		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			http.Error(w, "invalid JSON body", http.StatusBadRequest)
			return
		}
		writeJSON(w, http.StatusCreated, UserDTO{ID: createdID, Name: req.Name, Email: req.Email})
	})
	return mux
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set(httpx.HeaderContentType, httpx.MIMEApplicationJSON)
	w.WriteHeader(status)
	err := json.NewEncoder(w).Encode(v)
	if err != nil {
		// Los headers ya se enviaron: solo queda cortar la respuesta.
		panic(http.ErrAbortHandler)
	}
}
