package hub

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// KdsWebDir returns the folder of the web kitchen build. FLO_KDS_WEB names it;
// without it, the hub looks for kds-web next to the binary.
func KdsWebDir() string {
	if d := strings.TrimSpace(os.Getenv("FLO_KDS_WEB")); d != "" {
		return d
	}
	exe, err := os.Executable()
	if err != nil {
		return "kds-web"
	}
	return filepath.Join(filepath.Dir(exe), "kds-web")
}

// kdsHandler serves the web kitchen build at /kds/. The build holds the
// compressed wasm files; the browser decodes them by Content-Encoding.
func (h *Hub) kdsHandler(w http.ResponseWriter, r *http.Request) {
	dir := KdsWebDir()
	if _, err := os.Stat(filepath.Join(dir, "index.html")); err != nil {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprintf(w, "The kitchen web build is not in %s. Run app/scripts/build-kds-web.sh and set FLO_KDS_WEB to its folder.\n", dir)
		return
	}
	name := r.PathValue("path")
	if name == "" || strings.HasSuffix(r.URL.Path, "/") {
		name = "index.html"
	}
	root := filepath.Clean(dir)
	full := filepath.Join(root, filepath.FromSlash(filepath.Clean("/"+name)))
	if full != root && !strings.HasPrefix(full, root+string(os.PathSeparator)) {
		http.NotFound(w, r)
		return
	}
	f, err := os.Open(full)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || st.IsDir() {
		http.NotFound(w, r)
		return
	}
	base := filepath.Base(full)
	setKdsHeaders(w.Header(), base)
	http.ServeContent(w, r, base, st.ModTime(), f)
}

func setKdsHeaders(h http.Header, base string) {
	name := base
	enc := ""
	switch {
	case strings.HasSuffix(name, ".gzip"):
		name, enc = strings.TrimSuffix(name, ".gzip"), "gzip"
	case strings.HasSuffix(name, ".gz"):
		name, enc = strings.TrimSuffix(name, ".gz"), "gzip"
	case strings.HasSuffix(name, ".br"):
		name, enc = strings.TrimSuffix(name, ".br"), "br"
	}
	if enc != "" {
		h.Set("Content-Encoding", enc)
		h.Add("Vary", "Accept-Encoding")
	}
	ctype := "application/octet-stream"
	switch {
	case strings.HasSuffix(name, ".wasm"):
		ctype = "application/wasm"
	case strings.HasSuffix(name, ".js"):
		ctype = "text/javascript; charset=utf-8"
	case strings.HasSuffix(name, ".css"):
		ctype = "text/css; charset=utf-8"
	case strings.HasSuffix(name, ".json"):
		ctype = "application/json"
	case strings.HasSuffix(name, ".webmanifest"):
		ctype = "application/manifest+json"
	case strings.HasSuffix(name, ".html"):
		ctype = "text/html; charset=utf-8"
	case strings.HasSuffix(name, ".txt"):
		ctype = "text/plain; charset=utf-8"
	}
	h.Set("Content-Type", ctype)
	if base == "index.html" || base == "nsgo.json" {
		h.Set("Cache-Control", "no-store")
	} else {
		h.Set("Cache-Control", "public, max-age=31536000, immutable")
	}
}
