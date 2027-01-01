package client

import "fmt"

// APIError se devuelve cuando el servidor responde con un status distinto de 2xx.
type APIError struct {
	StatusCode int
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("api error: status %d: %s", e.StatusCode, e.Body)
}
