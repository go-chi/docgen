package docgen_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/docgen"
)

func TestMarkdownPreservesCatchAllRoutes(t *testing.T) {
	router := chi.NewRouter()
	handler := func(http.ResponseWriter, *http.Request) {}
	router.Get("/files", handler)
	router.Get("/files/*", handler)
	router.Route("/api", func(sub chi.Router) {
		sub.Get("/assets/*", handler)
	})

	got := docgen.MarkdownRoutesDoc(router, docgen.MarkdownOpts{})
	for _, want := range []string{
		"<summary>`/files`</summary>",
		"<summary>`/files/*`</summary>",
		"<summary>`/api/assets/*`</summary>",
		"- **/files/\\***",
		"- **/assets/\\***",
		"- **/api**",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in generated Markdown:\n%s", want, got)
		}
	}
}
