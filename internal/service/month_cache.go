package service

import (
	"container/list"
	"sync"
	"time"

	"github.com/wisya/jadwal-sholat-api/internal/calculation"
	"github.com/wisya/jadwal-sholat-api/internal/model"
)

type monthKey struct {
	cityID string
	year   int
	month  time.Month
	method calculation.Method
}

type monthEntry struct {
	key  monthKey
	load func() map[string]model.Jadwal
}

type monthCache struct {
	mu           sync.Mutex
	capacity     int
	hits, misses uint64
	recent       list.List
	entries      map[monthKey]*list.Element
}

func newMonthCache(capacity int) *monthCache {
	return &monthCache{capacity: capacity, entries: make(map[monthKey]*list.Element)}
}

var monthlySchedules = newMonthCache(128)

// Perhitungan berjalan di luar mutex agar kota lain tidak ikut menunggu.
// Panggilan untuk entri yang sama berbagi hasil yang hanya boleh dibaca.
func (c *monthCache) get(key monthKey, compute func() map[string]model.Jadwal) map[string]model.Jadwal {
	c.mu.Lock()
	elem := c.entries[key]
	if elem == nil {
		c.misses++
		entry := monthEntry{key, sync.OnceValue(compute)}
		elem = c.recent.PushFront(entry)
		c.entries[key] = elem
		if c.recent.Len() > c.capacity {
			oldest := c.recent.Remove(c.recent.Back()).(monthEntry)
			delete(c.entries, oldest.key)
		}
	} else {
		c.hits++
		c.recent.MoveToFront(elem)
	}
	load := elem.Value.(monthEntry).load
	c.mu.Unlock()
	return load()
}

// DrainMonthStats returns lookup counts since the previous sampling interval.
func DrainMonthStats() (uint64, uint64) { return monthlySchedules.drainStats() }
func (c *monthCache) drainStats() (uint64, uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	hits, misses := c.hits, c.misses
	c.hits, c.misses = 0, 0
	return hits, misses
}
