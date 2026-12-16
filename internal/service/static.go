package service

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"sync"
	"time"

	"github.com/wisya/jadwal-sholat-api/data"
	"github.com/wisya/jadwal-sholat-api/internal/calculation"
	"github.com/wisya/jadwal-sholat-api/internal/model"
)

// Static hanya untuk jadwal kota, tidak diteruskan ke kalkulator astronomi.
const Static calculation.Method = "static"

var ErrStaticArchive = errors.New("arsip SIHAT tidak dapat dibaca")
var errStaticMissing = errors.New("jadwal SIHAT untuk lokasi dan periode ini tidak tersedia di arsip")

var sihatArchive = sync.OnceValues(func() (*zip.Reader, error) {
	return zip.NewReader(strings.NewReader(data.SIHAT), int64(len(data.SIHAT)))
})

func staticMonth(id string, date time.Time) (map[string]model.Jadwal, error) {
	switch id {
	case "3171", "3172", "3173", "3174", "3175":
		id = "3191"
	}
	archive, err := sihatArchive()
	if err != nil {
		return nil, ErrStaticArchive
	}
	name := id + "-" + date.Format("2006-01") + ".json"
	if _, err := fs.Stat(archive, name); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, errStaticMissing
		}
		return nil, ErrStaticArchive
	}
	days := monthlySchedules.get(monthKey{id, date.Year(), date.Month(), Static}, func() map[string]model.Jadwal {
		raw, err := fs.ReadFile(archive, name)
		var rows [][]string
		if err != nil || json.Unmarshal(raw, &rows) != nil || len(rows) != time.Date(date.Year(), date.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day() {
			return nil
		}
		days := make(map[string]model.Jadwal, len(rows))
		for i, row := range rows {
			if len(row) != 9 {
				return nil
			}
			days[fmt.Sprintf("%s-%02d", date.Format("2006-01"), i+1)] = model.Jadwal{
				Tanggal: row[0], Imsak: row[1], Subuh: row[2], Terbit: row[3], Dhuha: row[4], Dzuhur: row[5], Ashar: row[6], Maghrib: row[7], Isya: row[8],
			}
		}
		return days
	})
	if days == nil {
		return nil, ErrStaticArchive
	}
	return days, nil
}
