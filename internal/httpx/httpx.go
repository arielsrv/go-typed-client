// Package httpx tiene las constantes HTTP que la librería estándar no trae:
// nombres de header, media types y esquemas de autenticación.
// Los status codes ya están en net/http (http.StatusOK, etc.).
package httpx

import "net/http"

// Nombres de header (forma canónica, como los devuelve [http.CanonicalHeaderKey]).
const (
	HeaderAccept        = "Accept"
	HeaderAuthorization = "Authorization"
	HeaderContentType   = "Content-Type"
)

// Media types.
const (
	MIMEApplicationJSON = "application/json"
)

// Esquemas de autenticación para el header Authorization.
const (
	AuthSchemeBearer = "Bearer"
)

// BearerToken arma el valor del header Authorization para un token Bearer.
func BearerToken(token string) string {
	return AuthSchemeBearer + " " + token
}

// IsSuccess informa si el status code es 2xx.
func IsSuccess(statusCode int) bool {
	return statusCode >= http.StatusOK && statusCode < http.StatusMultipleChoices
}
