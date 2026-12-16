package calculation

import (
	"math"
	"testing"
)

func TestToJulianDay(t *testing.T) {
	// 1 Jan 2000, 12:00 UT = JD 2451545.0
	got := ToJulianDay(2000, 1, 1.5)
	want := 2451545.0
	if math.Abs(got-want) > 0.01 {
		t.Errorf("ToJulianDay(2000, 1, 1.5) = %f, want %f", got, want)
	}
}

func TestSunPosition_Equinox(t *testing.T) {
	// Pada ~20 Maret (equinox), deklinasi mendekati 0°
	jd := ToJulianDay(2026, 3, 20)
	sun := CalcSunPosition(jd)

	if math.Abs(sun.Declination) > 1.0 {
		t.Errorf("Deklinasi saat equinox = %.2f°, harusnya mendekati 0°", sun.Declination)
	}
}

func TestSunPosition_Solstice(t *testing.T) {
	// Pada ~21 Juni (summer solstice), deklinasi mendekati +23.44°
	jd := ToJulianDay(2026, 6, 21)
	sun := CalcSunPosition(jd)

	if sun.Declination < 22.0 || sun.Declination > 24.0 {
		t.Errorf("Deklinasi saat solstice = %.2f°, harusnya 22°-24°", sun.Declination)
	}
}

func TestEquationOfTimeMarchWrap(t *testing.T) {
	for day := 19; day <= 23; day++ {
		eot := CalcSunPosition(ToJulianDay(2026, 3, float64(day))).EquationOfTime
		if !(eot > -9 && eot < -5) {
			t.Errorf("March %d: got %f minutes", day, eot)
		}
	}
}
