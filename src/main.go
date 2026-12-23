// OpenSpeedTest server for FygoOS, without nginx or Docker.
//
// Listening (Unix socket for the FygoOS window, port on 127.0.0.1 or on all
// addresses with external access) comes from gateway-fygoos.
package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"flag"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	gateway "github.com/ValentinDoche/gateway-fygoos"
)

const (
	downloadSize = 30 << 20 // same size as OpenSpeedTest's "downloading" file
	uploadLimit  = 35 << 20
)

var (
	wwwDir   = flag.String("www", "www", "OpenSpeedTest web files")
	sockPath = flag.String("socket", "app.sock", "Unix socket for the FygoOS gateway")
	prefix   = flag.String("prefix", "/app/openspeedtest", "gateway path prefix")
	settings = flag.String("settings", "settings", "settings file (port_access=, port=)")

	chunk   = make([]byte, 1<<20)
	patched = map[string][]byte{}
	csp     string
)

// noListing serves files but no directory listings.
type noListing struct{ http.FileSystem }

func (fs noListing) Open(name string) (http.File, error) {
	f, err := fs.FileSystem.Open(name)
	if err != nil {
		return nil, err
	}
	if st, err := f.Stat(); err == nil && st.IsDir() {
		f.Close()
		return nil, os.ErrNotExist
	}
	return f, nil
}

// pageHeaders adds security headers to the HTML page. Its inline scripts are
// allowed by hash; inline style attributes need 'unsafe-inline' for styles.
// connect-src stays open: OpenSpeedTest can test against another server
// (?Host=). No frame-ancestors: embedding OpenSpeedTest is a supported use.
func pageHeaders(w http.ResponseWriter) {
	h := w.Header()
	h.Set("Content-Security-Policy", csp)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
}

var inlineScript = regexp.MustCompile(`(?s)<script(?:\s+type="text/javascript")?\s*>(.*?)</script>`)

func buildCSP(page []byte) string {
	src := "'self'"
	for _, m := range inlineScript.FindAllSubmatch(page, -1) {
		sum := sha256.Sum256(m[1])
		src += " 'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
	}
	return "default-src 'self'; script-src " + src + "; style-src 'self' 'unsafe-inline'; " +
		"img-src 'self' data:; connect-src *; object-src 'self'; base-uri 'self'; form-action 'none'"
}

func noStore(w http.ResponseWriter) {
	h := w.Header()
	h.Set("Cache-Control", "no-store, no-cache, max-age=0, no-transform")
	h.Set("Access-Control-Allow-Origin", "*")
	h.Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	h.Set("Access-Control-Allow-Headers", "Content-Type")
}

func handler() http.Handler {
	static := http.FileServer(noListing{http.Dir(*wwwDir)})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		if p == *prefix {
			target := *prefix + "/"
			if r.URL.RawQuery != "" {
				target += "?" + r.URL.RawQuery
			}
			http.Redirect(w, r, target, http.StatusMovedPermanently)
			return
		}
		// The gateway may or may not strip the prefix: accept both.
		p = strings.TrimPrefix(p, *prefix)
		if p == "" {
			p = "/"
		}
		switch {
		case r.Method == http.MethodOptions:
			noStore(w)
		case p == "/downloading":
			noStore(w)
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Header().Set("Content-Length", strconv.Itoa(downloadSize))
			if r.Method == http.MethodHead {
				return
			}
			for sent := 0; sent < downloadSize; sent += len(chunk) {
				if _, err := w.Write(chunk); err != nil {
					return
				}
			}
		case p == "/upload":
			noStore(w)
			_, err := io.Copy(io.Discard, http.MaxBytesReader(w, r.Body, uploadLimit))
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				w.WriteHeader(http.StatusRequestEntityTooLarge)
			}
		default:
			if b, ok := patched[p]; ok {
				noStore(w)
				if p == "/" || p == "/index.html" {
					pageHeaders(w)
				}
				http.ServeContent(w, r, p, time.Time{}, bytes.NewReader(b))
				return
			}
			r2 := r.Clone(r.Context())
			r2.URL.Path = p
			static.ServeHTTP(w, r2)
		}
	})
}

// themeScript follows the FygoOS theme when the app runs in a FygoOS window:
// FygoOS sets theme-mode="dark" on its <body>, and the gateway makes the
// window same-origin, so we can read and watch it. Outside FygoOS (external
// access), the light theme stays.
const themeScript = `(function () {
  var body;
  try { if (window.parent !== window) body = window.parent.document.body; } catch (e) {}
  if (!body) return;
  function show(id, on) { var e = document.getElementById(id); if (e) e.style.display = on ? "inline-block" : "none"; }
  function apply() {
    var dark = body.getAttribute("theme-mode") === "dark";
    var link = document.getElementById("darkmode");
    if (dark && !link) {
      link = document.createElement("link");
      link.id = "darkmode"; link.rel = "stylesheet"; link.href = "assets/css/darkmode.css";
      document.head.appendChild(link);
    }
    if (!dark && link) link.parentNode.removeChild(link);
    show("nightmode", dark); show("nightmode-Mob", dark);
    show("daymode", !dark); show("daymode-Mob", !dark);
  }
  window.addEventListener("load", function () {
    apply();
    new MutationObserver(apply).observe(body, { attributes: true, attributeFilter: ["theme-mode"] });
  });
})();
`

// loadPatched serves index.html and darkmode.js without the browser's dark
// mode detection (light by default), plus the FygoOS theme script.
func loadPatched() {
	for _, f := range []string{"/index.html", "/assets/js/darkmode.js"} {
		b, err := os.ReadFile(filepath.Join(*wwwDir, f))
		if err != nil {
			log.Fatal(err)
		}
		patched[f] = bytes.ReplaceAll(b, []byte("(prefers-color-scheme: dark)"), []byte("(prefers-color-scheme: no-auto-dark)"))
	}
	patched["/index.html"] = bytes.Replace(patched["/index.html"],
		[]byte(`<script src="assets/js/darkmode.js"></script>`),
		[]byte(`<script src="assets/js/darkmode.js"></script>`+"\n  "+`<script src="fygoos-theme.js"></script>`), 1)
	patched["/fygoos-theme.js"] = []byte(themeScript)
	patched["/"] = patched["/index.html"]
	csp = buildCSP(patched["/index.html"])
}

func main() {
	flag.Parse()
	rand.Read(chunk)
	loadPatched()
	// Socket for the FygoOS window, port from the settings (shared gateway).
	if err := gateway.Serve(context.Background(), handler(), *sockPath, *settings); err != nil {
		log.Fatal(err)
	}
}
