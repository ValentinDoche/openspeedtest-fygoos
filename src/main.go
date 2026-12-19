// OpenSpeedTest server for FygoOS, without nginx or Docker.
//
// It always listens on a Unix socket for the FygoOS gateway, and on the TCP
// port from the settings file: on 127.0.0.1 only, or on all addresses when
// external access is on. The settings file is re-read every 5 seconds, so
// changes apply without a restart.
package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"flag"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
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
)

func noStore(w http.ResponseWriter) {
	h := w.Header()
	h.Set("Cache-Control", "no-store, no-cache, max-age=0, no-transform")
	h.Set("Access-Control-Allow-Origin", "*")
	h.Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
}

func handler() http.Handler {
	static := http.FileServer(http.Dir(*wwwDir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		if p == *prefix {
			http.Redirect(w, r, *prefix+"/", http.StatusMovedPermanently)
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
			io.Copy(io.Discard, http.MaxBytesReader(w, r.Body, uploadLimit))
		default:
			if b, ok := patched[p]; ok {
				noStore(w)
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
}

// wantedAddr returns the TCP address to listen on: the port on 127.0.0.1, or
// on all addresses when external access is on. Empty when no valid port is set.
func wantedAddr() string {
	b, _ := os.ReadFile(*settings)
	on, port := false, 0
	for _, l := range strings.Split(string(b), "\n") {
		k, v, _ := strings.Cut(strings.TrimSpace(l), "=")
		switch k {
		case "port_access":
			on = v == "true"
		case "port":
			port, _ = strconv.Atoi(v)
		}
	}
	if port < 1024 || port > 65535 {
		return ""
	}
	if on {
		return ":" + strconv.Itoa(port)
	}
	return "127.0.0.1:" + strconv.Itoa(port)
}

func main() {
	flag.Parse()
	rand.Read(chunk)
	loadPatched()
	h := handler()

	os.Remove(*sockPath)
	ul, err := net.Listen("unix", *sockPath)
	if err != nil {
		log.Fatal(err)
	}
	os.Chmod(*sockPath, 0666)
	go http.Serve(ul, h)
	log.Printf("listening on %s", *sockPath)

	var tcp *http.Server
	current, failed := "", ""
	sync := func() {
		want := wantedAddr()
		if want == current {
			return
		}
		if tcp != nil {
			tcp.Shutdown(context.Background())
			log.Printf("closed %s", current)
			tcp, current = nil, ""
		}
		if want == "" {
			return
		}
		ln, err := net.Listen("tcp", want)
		if err != nil {
			if failed != want {
				log.Printf("cannot listen on %s: %v (retrying every 5 s)", want, err)
				failed = want
			}
			return
		}
		failed = ""
		tcp, current = &http.Server{Handler: h}, want
		go tcp.Serve(ln)
		log.Printf("listening on %s", want)
	}
	sync()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, syscall.SIGINT)
	tick := time.NewTicker(5 * time.Second)
	for {
		select {
		case <-tick.C:
			sync()
		case <-sig:
			ul.Close()
			os.Remove(*sockPath)
			return
		}
	}
}
