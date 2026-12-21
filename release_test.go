package main

import (
	"encoding/json"
	"html"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/wisya/jadwal-sholat-api/data"
	"github.com/wisya/jadwal-sholat-api/internal/service"
)

func TestReleaseDocs(t *testing.T) {
	if err := service.InitCities(data.CitiesJSON); err != nil {
		t.Fatal(err)
	}
	mux := routes()
	get := func(path string) []byte {
		t.Helper()
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 {
			t.Fatalf("%s: %d", path, w.Code)
		}
		return w.Body.Bytes()
	}
	version, err := os.ReadFile("VERSION")
	if err != nil {
		t.Fatal(err)
	}
	var metadata struct{ Data struct{ Version string } }
	var spec struct {
		Info  struct{ Version string }
		Paths map[string]json.RawMessage
	}
	if err = json.Unmarshal(get("/api/v1/sholat"), &metadata); err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(get("/api/v1/openapi.json"), &spec); err != nil {
		t.Fatal(err)
	}
	if metadata.Data.Version != strings.TrimSpace(string(version)) || metadata.Data.Version != spec.Info.Version {
		t.Fatal("VERSION, metadata and OpenAPI must agree")
	}
	page := get("/api/v1/docs")
	links := regexp.MustCompile(`href="(/api/v1/[^"]+)"`).FindAllSubmatch(page, -1)
	if len(links) < len(spec.Paths) {
		t.Fatal("missing documentation links")
	}
	for _, link := range links {
		path := html.UnescapeString(string(link[1]))
		if !json.Valid(get(path)) {
			t.Errorf("invalid JSON from %s", path)
		}
	}
}
