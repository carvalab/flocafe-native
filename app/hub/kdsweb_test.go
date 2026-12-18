package hub

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestKdsWebNotBuiltAnswersClear404(t *testing.T) {
	t.Setenv("FLO_KDS_WEB", t.TempDir())
	h := &Hub{}
	rec := httptest.NewRecorder()
	h.kdsHandler(rec, httptest.NewRequest(http.MethodGet, "/kds/", nil))
	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "build-kds-web.sh") {
		t.Fatalf("status %d body %q", rec.Code, rec.Body.String())
	}
}

func TestKdsWebServesBuildWithCompressionHeaders(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{
		"index.html":        "<!doctype html>",
		"app.abc.wasm.gz":   "gzbytes",
		"app.abc.wasm.br":   "brbytes",
		"app.abc.wasm.gzip": "gzipbytes",
		"Kds.abc.js":        "js",
		"page.abc.css":      "css",
		"nsgo.json":         "{}",
		"../outside/secret": "no",
	} {
		p := filepath.Join(dir, name)
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("FLO_KDS_WEB", dir)
	h := &Hub{}
	cases := []struct {
		path, ctype, enc, body string
	}{
		{"/kds/", "text/html; charset=utf-8", "", "<!doctype html>"},
		{"/kds/index.html", "text/html; charset=utf-8", "", "<!doctype html>"},
		{"/kds/app.abc.wasm.gz", "application/wasm", "gzip", "gzbytes"},
		{"/kds/app.abc.wasm.br", "application/wasm", "br", "brbytes"},
		{"/kds/app.abc.wasm.gzip", "application/wasm", "gzip", "gzipbytes"},
		{"/kds/Kds.abc.js", "text/javascript; charset=utf-8", "", "js"},
		{"/kds/page.abc.css", "text/css; charset=utf-8", "", "css"},
		{"/kds/nsgo.json", "application/json", "", "{}"},
	}
	for _, c := range cases {
		req := httptest.NewRequest(http.MethodGet, c.path, nil)
		req.SetPathValue("path", strings.TrimPrefix(c.path, "/kds/"))
		rec := httptest.NewRecorder()
		h.kdsHandler(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status %d", c.path, rec.Code)
		}
		if got := rec.Header().Get("Content-Type"); got != c.ctype {
			t.Errorf("%s: Content-Type %q, want %q", c.path, got, c.ctype)
		}
		if got := rec.Header().Get("Content-Encoding"); got != c.enc {
			t.Errorf("%s: Content-Encoding %q, want %q", c.path, got, c.enc)
		}
		if rec.Body.String() != c.body {
			t.Errorf("%s: body %q, want %q", c.path, rec.Body.String(), c.body)
		}
	}
	// A path that climbs out of the build folder is refused.
	req := httptest.NewRequest(http.MethodGet, "/kds/..%2Foutside%2Fsecret", nil)
	req.SetPathValue("path", "../outside/secret")
	rec := httptest.NewRecorder()
	h.kdsHandler(rec, req)
	if rec.Code == http.StatusOK {
		t.Fatalf("path traversal served: %q", rec.Body.String())
	}
}
