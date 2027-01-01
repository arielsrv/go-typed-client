# go-typed-client

[![CI](https://github.com/arielsrv/go-typed-client/actions/workflows/ci.yml/badge.svg)](https://github.com/arielsrv/go-typed-client/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/arielsrv/go-typed-client/client.svg)](https://pkg.go.dev/github.com/arielsrv/go-typed-client/client)

Cliente HTTP/JSON tipado para Go, construido con los **métodos genéricos** de Go 1.27: el tipo de la respuesta se elige en cada llamada.

```go
user, err := c.Get[UserDTO](ctx, "/users/1")
```

## Requisitos

- Go **1.27** o superior (los métodos genéricos son una feature del lenguaje de 1.27).

## Instalación

```bash
go get github.com/arielsrv/go-typed-client/client
```

> Es un proyecto de ejemplo para mostrar métodos genéricos, no una librería mantenida.

## Uso

### Crear el cliente

```go
c := client.NewClient("https://api.example.com",
    client.WithTimeout(5*time.Second),
    client.WithBearerToken(token),
    client.WithHeader("X-Request-Source", "billing"),
)
```

| Opción | Qué hace |
|---|---|
| `WithTimeout(d)` | Timeout total de cada request (default: 10s) |
| `WithBearerToken(token)` | Agrega `Authorization: Bearer <token>` |
| `WithHeader(key, value)` | Agrega un header a todos los requests |
| `WithHTTPClient(hc)` | Usa tu propio `*http.Client` (transport, proxies, tests) |

### GET

```go
type UserDTO struct {
    ID    int    `json:"id"`
    Name  string `json:"name"`
    Email string `json:"email"`
}

user, err := c.Get[UserDTO](ctx, "/users/1")
users, err := c.Get[[]UserDTO](ctx, "/users") // mismo método, otro tipo
```

### POST

El tipo del body se infiere del argumento; solo se indica el de la respuesta:

```go
created, err := c.Post[UserDTO](ctx, "/users", CreateUserRequest{Name: "Ana"})
```

### Errores

Si el servidor responde con un status que no es 2xx, el error es un `*client.APIError` con el status y (hasta 4 KiB de) el cuerpo:

```go
_, err := c.Get[UserDTO](ctx, "/users/999")
if apiErr, ok := errors.AsType[*client.APIError](err); ok {
    log.Printf("status %d: %s", apiErr.StatusCode, apiErr.Body)
}
```

Los errores de red, serialización y decodificación vienen envueltos con `%w`, así que `errors.Is` / `errors.AsType` funcionan sobre ellos (p. ej. `errors.Is(err, context.DeadlineExceeded)` si vence el `ctx`).

## Tests y mocks: la interfaz `Getter`

Los métodos genéricos **no pueden formar parte de una interfaz ni implementarla**, así que `c.Get[T]` no se puede mockear directamente. Para eso está `Getter`, una interfaz no genérica, y la función `client.Get[T]`, que da la versión tipada sobre cualquier `Getter`:

```go
type Getter interface {
    GetInto(ctx context.Context, path string, out any) error
}

// En tu servicio, dependé de la interfaz:
func userName(ctx context.Context, g client.Getter, id string) (string, error) {
    u, err := client.Get[UserDTO](ctx, g, "/users/"+id)
    if err != nil {
        return "", err
    }
    return u.Name, nil
}
```

`*client.Client` implementa `Getter`, y en los tests podés pasar un fake escrito a mano o el mock de [mockery](https://vektra.github.io/mockery/) (`MockGetter`). Hay ejemplos de los dos en [`client/getter_test.go`](client/getter_test.go) y [`client/getter_mock_test.go`](client/getter_mock_test.go).

## Ejemplo

[`main.go`](main.go) levanta un servidor falso con `httptest` y usa el cliente contra él, así que corre sin red:

```bash
go run .
```

## Desarrollo

```bash
make            # lista los targets
make check      # todo lo que corre CI
```

| Target | Qué hace |
|---|---|
| `make generate` | Regenera los mocks con mockery |
| `make lint` | golangci-lint con la [config de maratori](https://github.com/maratori/golangci-lint-config) |
| `make lint-fix` | Formatea y aplica los arreglos automáticos del linter |
| `make test` | Tests con `-race` y `-shuffle=on` |
| `make cover` | Coverage por función del paquete `client` |
| `make vuln` | `govulncheck`: vulnerabilidades conocidas |
| `make nilaway` | `nilaway`: posibles nil panics |

Herramientas:

- **golangci-lint v2.16.0**: se instala aparte (p. ej. `brew install golangci-lint`).
- **mockery, govulncheck y nilaway**: están declaradas como `tool` en `go.mod` y se corren con `go tool`, no hace falta instalarlas.

### Estructura

```
.
├── client/            # el cliente (paquete público)
│   ├── client.go      # Client, NewClient y el núcleo HTTP no genérico
│   ├── methods.go     # métodos genéricos Get[T] y Post[Resp, Req]
│   ├── getter.go      # interfaz Getter, GetInto y la función Get[T]
│   ├── options.go     # opciones funcionales
│   └── errors.go      # APIError
├── internal/httpx/    # constantes HTTP (headers, media types) y helpers
├── main.go            # ejemplo de uso
├── dto.go             # DTOs del ejemplo
└── fakeapi.go         # servidor falso del ejemplo
```

### CI

[`.github/workflows/ci.yml`](.github/workflows/ci.yml) corre en cada push a `main` y en cada PR: verifica que `go mod tidy` y los mocks generados no dejen cambios, y corre `make check`.

## Licencia

[MIT](LICENSE). El archivo [`.golangci.yml`](.golangci.yml) es de [Marat Reimers](https://github.com/maratori/golangci-lint-config), también bajo licencia MIT.
