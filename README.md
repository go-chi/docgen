# docgen

Generate route documentation from a [chi](https://github.com/go-chi/chi) router
without starting an HTTP server.

## Example

From the root of a checkout, save this program as `example/main.go` in a new
`example` directory.

```go
package main

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/docgen"
)

func main() {
	r := chi.NewRouter()
	r.Get("/users/{id}", getUser)

	fmt.Println(docgen.JSONRoutesDoc(r))
}

func getUser(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, chi.URLParam(r, "id"))
}
```

Run `go run ./example` to see the JSON entry for `GET /users/{id}`.
To print just the route pattern, replace the print statement with
`docgen.PrintRoutes(r)` and run it again.

## Testing

Run `go test ./...` from the repository root to test both `docgen` and `raml`.
For a larger router with middleware and nested routes, see
[`TestMuxBig`](docgen_test.go).
