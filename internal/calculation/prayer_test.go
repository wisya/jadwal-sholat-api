package calculation

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// toMinutes konversi "HH:mm" ke total menit untuk perbandingan.
func toMinutes(t string) int {
	parts := strings.Split(t, ":")
	h := 0
	m := 0
	fmt.Sscanf(parts[0], "%d", &h)
	fmt.Sscanf(parts[1], "%d", &m)
	return h*60 + m
}

func TestPrayerTimes_Jakarta_Order(t *testing.T) {
	// Jakarta: lat=-6.2, lng=106.8, timezone=7 (WIB)
	date := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)
	jadwal := CalculatePrayerTimes(-6.2, 106.8, 0, 7, date)

	// Verifikasi format HH:mm
	times := []string{
		jadwal.Imsak, jadwal.Subuh, jadwal.Terbit, jadwal.Dhuha,
		jadwal.Dzuhur, jadwal.Ashar, jadwal.Maghrib, jadwal.Isya,
	}

	for _, tm := range times {
		if len(tm) != 5 || tm[2] != ':' {
			t.Errorf("Format waktu salah: %q, expected HH:mm", tm)
		}
	}

	// Verifikasi urutan logis:
	// Imsak < Subuh < Terbit < Dhuha < Dzuhur < Ashar < Maghrib < Isya
	order := []string{"imsak", "subuh", "terbit", "dhuha", "dzuhur", "ashar", "maghrib", "isya"}
	mins := make([]int, len(times))
	for i, tm := range times {
		mins[i] = toMinutes(tm)
	}

	for i := 0; i < len(mins)-1; i++ {
		if mins[i] >= mins[i+1] {
			t.Errorf("Urutan salah: %s (%s) >= %s (%s)",
				order[i], times[i], order[i+1], times[i+1])
		}
	}
}

func TestPrayerTimes_Jakarta_ReasonableValues(t *testing.T) {
	// Verifikasi bahwa Dzuhur Jakarta sekitar 11:30-12:30
	date := time.Date(2026, 7, 15, 0, 0, 0, 0, time.UTC)
	jadwal := CalculatePrayerTimes(-6.2, 106.8, 0, 7, date)

	dzuhurMin := toMinutes(jadwal.Dzuhur)
	if dzuhurMin < 11*60 || dzuhurMin > 12*60+30 {
		t.Errorf("Dzuhur Jakarta = %s, harusnya sekitar 11:30-12:30", jadwal.Dzuhur)
	}

	// Maghrib Jakarta sekitar 17:30-18:30
	maghribMin := toMinutes(jadwal.Maghrib)
	if maghribMin < 17*60 || maghribMin > 18*60+30 {
		t.Errorf("Maghrib Jakarta = %s, harusnya sekitar 17:30-18:30", jadwal.Maghrib)
	}
}

func TestExactMinuteBoundaries(t *testing.T) {
	for i := 0; i < 1440; i++ {
		h := float64(i) / 60
		want := fmt.Sprintf("%02d:%02d", i/60, i%60)
		if got := formatTime(h); got != want {
			t.Fatalf("minute %d: got %s, want %s", i, got, want)
		}
		if got := formatTime(h - 1.0/3600); toMinutes(got) != (i+1439)%1440 {
			t.Fatalf("one second before %s: got %s", want, got)
		}
	}
}
