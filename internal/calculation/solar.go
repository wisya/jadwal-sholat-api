package calculation

import "math"

// SunPosition berisi hasil perhitungan posisi matahari.
type SunPosition struct {
	Declination    float64 // Deklinasi matahari dalam DERAJAT
	EquationOfTime float64 // Equation of Time dalam MENIT
}

// ToJulianDay mengkonversi tanggal Gregorian ke Julian Day.
// Referensi: Jean Meeus, "Astronomical Algorithms", Chapter 7.
func ToJulianDay(year, month int, day float64) float64 {
	if month <= 2 {
		year -= 1
		month += 12
	}
	A := math.Floor(float64(year) / 100)
	B := 2 - A + math.Floor(A/4)

	return math.Floor(365.25*float64(year+4716)) +
		math.Floor(30.6001*float64(month+1)) +
		day + B - 1524.5
}

// CalcSunPosition menghitung deklinasi dan equation of time untuk sebuah Julian Day.
// Algoritma approksimasi dari US Naval Observatory.
func CalcSunPosition(jd float64) SunPosition {
	// Jumlah hari dari epoch J2000.0 (1 Jan 2000, 12:00 UT)
	D := jd - 2451545.0

	// Mean anomaly matahari (derajat)
	g := fixAngle(357.529 + 0.98560028*D)

	// Mean longitude matahari (derajat)
	q := fixAngle(280.459 + 0.98564736*D)

	// Ecliptic longitude matahari (derajat)
	L := fixAngle(q + 1.915*sinDeg(g) + 0.020*sinDeg(2*g))

	// Obliquity of ecliptic / kemiringan sumbu bumi (derajat)
	e := 23.439 - 0.00000036*D

	// Right Ascension (jam)
	RA := arctan2Deg(cosDeg(e)*sinDeg(L), cosDeg(L)) / 15.0

	// DEKLINASI matahari (derajat)
	declination := arcsinDeg(sinDeg(e) * sinDeg(L))

	// EQUATION OF TIME (menit)
	equationOfTime := (q/15.0 - fixHour(RA)) * 60.0

	return SunPosition{
		Declination:    declination,
		EquationOfTime: equationOfTime,
	}
}

// === HELPER TRIGONOMETRI ===

func degToRad(deg float64) float64 { return deg * math.Pi / 180.0 }
func radToDeg(rad float64) float64 { return rad * 180.0 / math.Pi }
func sinDeg(deg float64) float64   { return math.Sin(degToRad(deg)) }
func cosDeg(deg float64) float64   { return math.Cos(degToRad(deg)) }
func tanDeg(deg float64) float64   { return math.Tan(degToRad(deg)) }
func arcsinDeg(x float64) float64  { return radToDeg(math.Asin(x)) }
func arccosDeg(x float64) float64  { return radToDeg(math.Acos(x)) }
func arctan2Deg(y, x float64) float64 { return radToDeg(math.Atan2(y, x)) }

// fixAngle menormalisasi sudut ke rentang 0-360 derajat.
func fixAngle(a float64) float64 {
	a = a - 360.0*math.Floor(a/360.0)
	if a < 0 {
		a += 360.0
	}
	return a
}

// fixHour menormalisasi jam ke rentang 0-24.
func fixHour(h float64) float64 {
	h = h - 24.0*math.Floor(h/24.0)
	if h < 0 {
		h += 24.0
	}
	return h
}
