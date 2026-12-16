package model

// City merepresentasikan satu lokasi jadwal.
type City struct {
	Alias     string  `json:"alias,omitempty"`
	ID        string  `json:"id"`
	Lokasi    string  `json:"lokasi"`
	Provinsi  string  `json:"provinsi"`
	Lat       float64 `json:"lat"`
	Lng       float64 `json:"lng"`
	Elevation float64 `json:"elevation"`
	Timezone  string  `json:"timezone"`
}

// CityShort hanya berisi ID dan nama (untuk response daftar/pencarian).
type CityShort struct {
	ID     string `json:"id"`
	Lokasi string `json:"lokasi"`
}

// Jadwal berisi 8 waktu sholat dalam format "HH:mm".
type Jadwal struct {
	Tanggal string `json:"tanggal"`
	Imsak   string `json:"imsak"`
	Subuh   string `json:"subuh"`
	Terbit  string `json:"terbit"`
	Dhuha   string `json:"dhuha"`
	Dzuhur  string `json:"dzuhur"`
	Ashar   string `json:"ashar"`
	Maghrib string `json:"maghrib"`
	Isya    string `json:"isya"`
}

// JadwalResult untuk jadwal harian (1 hari) atau bulanan.
type JadwalResult struct {
	Meta      ScheduleMeta `json:"meta"`
	ID        string       `json:"id"`
	Lokasi    string       `json:"lokasi"`
	Provinsi  string       `json:"provinsi"`
	Koordinat Koordinat    `json:"koordinat"`
	Jadwal    any          `json:"jadwal"` // Jadwal (harian) atau map[string]Jadwal (bulanan)
}

// Koordinat lokasi.
type Koordinat struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

// APIResponse adalah format response standar untuk semua endpoint.
type APIResponse struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

type ScheduleMeta struct {
	Method    string            `json:"method"`
	Source    string            `json:"sumber"`
	Zone      string            `json:"zona_waktu"`
	Elevation float64           `json:"elevasi_m"`
	Months    map[string]string `json:"sumber_bulanan,omitempty"`
}
