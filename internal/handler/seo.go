package handler

import (
	"embed"
	"net/http"
)

//go:embed seo/*
var site embed.FS

// RegisterDiscovery only serves public metadata and the documentation entry point.
func RegisterDiscovery(mux *http.ServeMux) {
	mux.Handle("GET /{$}", http.RedirectHandler("/api/v1/docs", http.StatusMovedPermanently))
	for name, mime := range map[string]string{
		"robots.txt": "text/plain; charset=utf-8", "sitemap.xml": "application/xml", "preview.jpg": "image/jpeg", "icon.png": "image/png",
	} {
		mux.HandleFunc("GET /"+name, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", mime)
			http.ServeFileFS(w, r, site, "seo/"+name)
		})
	}
}

func NoIndex(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Robots-Tag", "noindex")
		next(w, r)
	}
}
