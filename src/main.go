// OpenSpeedTest server for FygoOS, without nginx or Docker.
//
// It listens on a Unix socket for the FygoOS gateway.
package main

import (
	"bytes"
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

// loadPatched serves index.html and darkmode.js with the light theme forced.
func loadPatched() {
	for _, f := range []string{"/index.html", "/assets/js/darkmode.js"} {
		b, err := os.ReadFile(filepath.Join(*wwwDir, f))
		if err != nil {
			log.Fatal(err)
		}
		patched[f] = bytes.ReplaceAll(b, []byte("(prefers-color-scheme: dark)"), []byte("(prefers-color-scheme: no-auto-dark)"))
	}
	patched["/"] = patched["/index.html"]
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

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, syscall.SIGINT)
	<-sig
	ul.Close()
	os.Remove(*sockPath)
}
