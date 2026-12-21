package handler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"github.com/wisya/jadwal-sholat-api/internal/calculation"
	"github.com/wisya/jadwal-sholat-api/internal/model"
)

type scheduleKey struct {
	id, period string
	method     calculation.Method
}
type representation struct {
	body []byte
	tag  string
}

// Hanya respons kota dengan periode tetap dan ukuran terbatas yang disimpan.
// Data kota dan arsip tidak berubah selama proses berjalan.
var responses = struct {
	sync.Mutex
	entries      map[scheduleKey]representation
	fifo         [256]scheduleKey
	next         int
	hits, misses uint64
}{entries: make(map[scheduleKey]representation)}

func cachedSchedule(key scheduleKey) (representation, bool) {
	responses.Lock()
	defer responses.Unlock()
	v, ok := responses.entries[key]
	if ok {
		responses.hits++
	} else {
		responses.misses++
	}
	return v, ok
}
func saveSchedule(key scheduleKey, v representation) {
	responses.Lock()
	defer responses.Unlock()
	if _, ok := responses.entries[key]; ok {
		return
	}
	delete(responses.entries, responses.fifo[responses.next])
	responses.fifo[responses.next] = key
	responses.next = (responses.next + 1) % len(responses.fifo)
	responses.entries[key] = v
}

func scheduleJSON(data any) representation {
	body, err := json.Marshal(model.APIResponse{Status: true, Message: "success", Data: data})
	if err != nil {
		return representation{}
	}
	body = append(body, '\n')
	return representation{body, fmt.Sprintf(`"%x"`, sha256.Sum256(body))}
}

func (v representation) serve(w http.ResponseWriter, r *http.Request, cache string) {
	if v.body == nil {
		http.Error(w, "JSON error", 500)
		return
	}
	w.Header().Set("Cache-Control", cache)
	w.Header().Set("ETag", v.tag)
	for _, line := range r.Header.Values("If-None-Match") {
		for token := range strings.SplitSeq(line, ",") {
			tag := strings.TrimSpace(token)
			if tag == "*" || strings.TrimPrefix(tag, "W/") == v.tag {
				w.WriteHeader(http.StatusNotModified)
				return
			}
		}
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Write(v.body)
}

// DrainResponseStats returns response cache lookups since the last sample.
func DrainResponseStats() (uint64, uint64) {
	responses.Lock()
	defer responses.Unlock()
	h, m := responses.hits, responses.misses
	responses.hits, responses.misses = 0, 0
	return h, m
}
