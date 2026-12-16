package handler

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDocsWithoutJavaScript(t *testing.T) {
	w := httptest.NewRecorder()
	ServeDocs(w, httptest.NewRequest("GET", "/api/v1/docs", nil))
	body := w.Body.String()
	for _, want := range []string{"<h1>Jadwal Sholat API</h1>", "Jadwal Berdasarkan Koordinat", `href="/api/v1/sholat/jadwal/3171/today"`, "<pre>", "/api/v1/openapi.json"} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %q", want)
		}
	}
	for _, bad := range []string{"<script", "<link", "ZgotmplZ"} {
		if strings.Contains(body, bad) {
			t.Errorf("unexpected %q", bad)
		}
	}
}
