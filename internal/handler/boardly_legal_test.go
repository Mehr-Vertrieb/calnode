package handler

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBoardlyLegalPages(t *testing.T) {
	h := &Handler{}
	for _, tc := range []struct{ path, want string }{
		{"/impressum", "HRB 774309"},
		{"/datenschutz", "termin.boardly.de"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			h.BoardlyLegal(w, httptest.NewRequest("GET", tc.path, nil))
			body := w.Body.String()
			if w.Code != 200 || !strings.Contains(body, tc.want) || !strings.Contains(body, "kontakt@boardly.de") || !strings.Contains(body, "</html>") {
				t.Fatalf("incomplete legal page: status %d", w.Code)
			}
			if !strings.HasPrefix(w.Header().Get("Content-Type"), "text/html") || w.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("missing legal page response headers")
			}
			for _, excluded := range []string{"<script", "googletagmanager", "facebook.net", "Calnode</a>"} {
				if strings.Contains(body, excluded) {
					t.Errorf("unexpected resource/advertisement %q", excluded)
				}
			}
		})
	}
	w := httptest.NewRecorder()
	h.BoardlyLegal(w, httptest.NewRequest("GET", "/missing", nil))
	if w.Code != 404 {
		t.Fatalf("unknown path: got %d", w.Code)
	}
}
