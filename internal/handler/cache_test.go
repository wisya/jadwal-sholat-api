package handler

import (
	"net/http/httptest"
	"testing"
)

func TestScheduleRevalidation(t *testing.T) {
	check := func(query, match string, status int) string {
		r := httptest.NewRequest("GET", "/?"+query, nil)
		r.SetPathValue("id", "3171")
		r.SetPathValue("period", "2026-03")
		r.Header.Set("If-None-Match", match)
		w := httptest.NewRecorder()
		GetJadwal(w, r)
		tag := w.Header().Get("ETag")
		if w.Code != status || tag == "" || (status == 304 && w.Body.Len() != 0) {
			t.Fatalf("status=%d tag=%s", w.Code, tag)
		}
		return tag
	}
	tag := check("", "", 200)
	check("method=default", `"other", W/`+tag, 304)
	check("method=static", tag, 200)
	check("method=tiered", "*", 304)
}
