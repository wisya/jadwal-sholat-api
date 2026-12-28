package handler

import (
	"encoding/json"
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
	// Structured metadata is inert. Reject executable scripts and stylesheet dependencies.
	_, rest, found := strings.Cut(body, `<script type="application/ld+json">`)
	metadata, _, closed := strings.Cut(rest, "</script>")
	if !found || !closed || !json.Valid([]byte(metadata)) {
		t.Fatal("invalid JSON-LD")
	}
	body = strings.Replace(body, `<script type="application/ld+json">`+metadata+"</script>", "", 1)
	body = strings.Replace(body, `<link rel="canonical" href="`, "", 1)
	body = strings.Replace(body, `<link rel="icon" href="/icon.png">`, "", 1)
	for _, bad := range []string{"<script", "<link", "ZgotmplZ"} {
		if strings.Contains(body, bad) {
			t.Errorf("unexpected %q", bad)
		}
	}
}
