package bootstrap_test

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path"
	"strings"
	"testing"
)

// addCharacterWithHeadshot adds a Character to a World and gives the Character a headshot, as the
// pages do, and gives the key. base is the address of the server, and empty with served.
func addCharacterWithHeadshot(
	t *testing.T, do func(*http.Request) (*http.Response, error), base, world, name string, png []byte,
) string {
	t.Helper()
	post := func(address, contentType string, body *bytes.Buffer) http.Header {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, base+address, body)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", contentType)
		res, err := do(req)
		if err != nil {
			t.Fatal(err)
		}
		if err := res.Body.Close(); err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != http.StatusOK {
			t.Fatalf("POST %s = %d", address, res.StatusCode)
		}
		return res.Header
	}

	characters := "/worlds/" + world + "/characters"
	form := url.Values{"name": {name}}.Encode()
	made := post(characters, "application/x-www-form-urlencoded", bytes.NewBufferString(form))
	address := made.Get("X-Chronicler-World-Address")
	key := path.Base(address)
	if !strings.Contains(address, "/character/") {
		t.Fatalf("address of the new Character = %q", address)
	}

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	file, err := mw.CreateFormFile("headshot_upload", "headshot.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write(png); err != nil {
		t.Fatal(err)
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	post(characters+"/"+key+"/images", mw.FormDataContentType(), &body)
	return key
}

// served answers a request with a handler, with no server.
type served struct{ handler http.Handler }

func (s served) Do(req *http.Request) (*http.Response, error) {
	rec := httptest.NewRecorder()
	s.handler.ServeHTTP(rec, req)
	return rec.Result(), nil
}
