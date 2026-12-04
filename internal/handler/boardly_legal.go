package handler

import (
	"embed"
	"net/http"
)

// Boardly distribution, changed 2026-12-04. Texts are taken from the Boardly
// website's December 2026 legal source; its scope is narrowed to this service.
// This file and templates/boardly are intentionally only in the Boardly image.
//
//go:embed templates/boardly/*.html templates/boardly/*.svg
var boardlyLegalFS embed.FS

func (h *Handler) BoardlyLegal(w http.ResponseWriter, r *http.Request) {
	var name string
	switch r.URL.Path {
	case "/boardly-logo.svg":
		name = "logo.svg"
	case "/impressum":
		name = "impressum.html"
	case "/datenschutz":
		name = "datenschutz.html"
	default:
		http.NotFound(w, r)
		return
	}
	body, err := boardlyLegalFS.ReadFile("templates/boardly/" + name)
	if err != nil {
		http.Error(w, "Seite nicht verfügbar", http.StatusInternalServerError)
		return
	}
	if name == "logo.svg" {
		w.Header().Set("Content-Type", "image/svg+xml")
	} else {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Write(body)
}
