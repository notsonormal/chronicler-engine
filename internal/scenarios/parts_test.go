package scenarios_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"path"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

// addCard makes a Character or a World Persona as the "+" dialog does, and gives her key.
// collection is "/worlds/<world>/characters" or "/worlds/<world>/personas".
func addCard(t *testing.T, a *harness.App, collection, name string) string {
	t.Helper()
	rec := a.Post(collection, url.Values{"name": {name}})
	if rec.Code != http.StatusOK || rec.Body.Len() != 0 {
		t.Fatalf("POST %s name=%q = %d %q, want empty 200", collection, name, rec.Code, rec.Body)
	}
	address, err := url.PathUnescape(rec.Header().Get("X-Chronicler-World-Address"))
	if err != nil || address == "" {
		t.Fatalf("POST %s: address = %q, %v", collection, address, err)
	}
	return path.Base(address)
}

// saveFields saves one field of a page after the other, as the page does. Each pair is a name and a value.
func saveFields(t *testing.T, a *harness.App, page string, pairs ...string) {
	t.Helper()
	for i := 0; i+1 < len(pairs); i += 2 {
		postExpectEmpty200(t, a, page, url.Values{pairs[i]: {pairs[i+1]}})
	}
}

// postPortraits saves the slot of a portrait, with the uploaded files or the picture that the
// fields name.
func postPortraits(t *testing.T, a *harness.App, page string, fields map[string]string, files ...uploadPart) *httptest.ResponseRecorder {
	t.Helper()
	return postMultipart(t, a, page+"/images", fields, files...)
}

// uploadPortraits is postPortraits for a save that must work.
func uploadPortraits(t *testing.T, a *harness.App, page string, fields map[string]string, files ...uploadPart) {
	t.Helper()
	if rec := postPortraits(t, a, page, fields, files...); rec.Code != http.StatusOK || rec.Body.Len() != 0 {
		t.Fatalf("POST %s/images = %d %q, want empty 200", page, rec.Code, rec.Body)
	}
}
