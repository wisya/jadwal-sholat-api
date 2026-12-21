package service

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/wisya/jadwal-sholat-api/internal/calculation"
	"github.com/wisya/jadwal-sholat-api/internal/model"
)

func TestMonthCacheConcurrentLRU(t *testing.T) {
	cache := newMonthCache(2)
	a := monthKey{"3171", 2026, time.January, calculation.Default}
	b := monthKey{"3273", 2026, time.January, calculation.Default}
	c := monthKey{"3171", 2026, time.February, calculation.Default}
	var calls atomic.Int32
	compute := func() map[string]model.Jadwal {
		calls.Add(1)
		return map[string]model.Jadwal{"day": {Subuh: "04:26"}}
	}
	var wg sync.WaitGroup
	for range 32 {
		wg.Go(func() {
			if cache.get(a, compute)["day"].Subuh != "04:26" {
				t.Error("missing schedule")
			}
		})
	}
	wg.Wait()
	if h, m := cache.drainStats(); h != 31 || m != 1 {
		t.Fatalf("hits=%d misses=%d", h, m)
	}
	if h, m := cache.drainStats(); h+m != 0 {
		t.Fatal("stale counts")
	}
	if calls.Load() != 1 {
		t.Fatalf("computed %d times", calls.Load())
	}
	for _, key := range []monthKey{b, a, c, a, b} {
		cache.get(key, compute)
	}
	if calls.Load() != 4 || len(cache.entries) != 2 || cache.entries[c] != nil {
		t.Fatal("unexpected LRU eviction")
	}
}

func TestMonthlyResultIsolation(t *testing.T) {
	if err := InitCities(sampleCitiesJSON); err != nil {
		t.Fatal(err)
	}
	get := func() map[string]model.Jadwal {
		result, err := GetJadwalBulanan("3171", "2028-02", calculation.Default)
		if err != nil {
			t.Fatal(err)
		}
		return result.Jadwal.(map[string]model.Jadwal)
	}
	first := get()
	delete(first, "2028-02-29")
	if len(get()) != 29 {
		t.Fatal("cached leap day lost")
	}
}
