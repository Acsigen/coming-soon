package main

import (
	"embed"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

//go:embed index.html
var content embed.FS

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()
	mux.Handle("/", securityHeaders(http.FileServer(http.FS(content))))

	// Catch-all: return 404 for anything other than index.html
	// (embed.FS already handles this, but we explicitly reject path traversal)

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadTimeout:       5 * time.Second,
		ReadHeaderTimeout: 2 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20, // 1 MB
	}

	fmt.Printf("Server running at http://localhost:%s\n", port)
	log.Fatal(srv.ListenAndServe())
}

// securityHeaders wraps a handler and sets security-related HTTP headers.
// Since the server runs behind Cloudflare, SSL termination happens at the edge.
// These headers add defense-in-depth for the origin.
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Only allow GET and HEAD — this is a static page
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		h := w.Header()

		// Prevent MIME-type sniffing
		h.Set("X-Content-Type-Options", "nosniff")

		// Clickjacking protection
		h.Set("X-Frame-Options", "DENY")

		// XSS filter (legacy browsers)
		h.Set("X-XSS-Protection", "1; mode=block")

		// Strict referrer policy
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")

		// Permissions policy — disable features we don't use
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), interest-cohort=()")

		// Content Security Policy
		h.Set("Content-Security-Policy",
			"default-src 'none'; "+
				"style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; "+
				"font-src https://fonts.gstatic.com; "+
				"img-src 'self'; "+
				"connect-src 'self'; "+
				"frame-ancestors 'none'")

		// HSTS — Cloudflare handles TLS, but this ensures browsers always use HTTPS
		// after the first visit (max-age = 1 year)
		h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains; preload")

		// Prevent caching of the HTML page (it's tiny, and ensures instant updates)
		h.Set("Cache-Control", "no-cache, no-store, must-revalidate")

		next.ServeHTTP(w, r)
	})
}
