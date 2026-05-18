package thaidate_test

import (
	"testing"
	"time"

	"github.com/mister-new/thaidate"
)

// fixedTime returns a fixed time for deterministic tests.
// Monday, 12 April 2026 = วันจันทร์ ที่ ๑๒ เมษายน พ.ศ.๒๕๖๙
func fixedTime() time.Time {
	return time.Date(2026, time.April, 12, 0, 0, 0, 0, time.UTC)
}

func TestToThaiDigits(t *testing.T) {
	cases := []struct {
		input int
		want  string
	}{
		{0, "๐"},
		{9, "๙"},
		{12, "๑๒"},
		{2569, "๒๕๖๙"},
	}
	for _, c := range cases {
		got := thaidate.ToThaiDigits(c.input)
		if got != c.want {
			t.Errorf("ToThaiDigits(%d) = %q, want %q", c.input, got, c.want)
		}
	}
}

func TestToThaiDigitsPadded(t *testing.T) {
	cases := []struct {
		n, width int
		want     string
	}{
		{4, 2, "๐๔"},
		{12, 2, "๑๒"},
		{7, 3, "๐๐๗"},
	}
	for _, c := range cases {
		got := thaidate.ToThaiDigitsPadded(c.n, c.width)
		if got != c.want {
			t.Errorf("ToThaiDigitsPadded(%d, %d) = %q, want %q", c.n, c.width, got, c.want)
		}
	}
}

func TestLong(t *testing.T) {
	got := thaidate.Long(fixedTime())
	want := "วันจันทร์ ที่ ๑๒ เมษายน พ.ศ.๒๕๖๙"
	if got != want {
		t.Errorf("Long() = %q, want %q", got, want)
	}
}

func TestShort(t *testing.T) {
	got := thaidate.Short(fixedTime())
	want := "๑๒/๐๔/๒๕๖๙"
	if got != want {
		t.Errorf("Short() = %q, want %q", got, want)
	}
}

func TestShortArabic(t *testing.T) {
	got := thaidate.ShortArabic(fixedTime())
	want := "12/04/2569"
	if got != want {
		t.Errorf("ShortArabic() = %q, want %q", got, want)
	}
}

func TestMedium(t *testing.T) {
	got := thaidate.Medium(fixedTime())
	want := "๑๒ เม.ย. ๒๕๖๙"
	if got != want {
		t.Errorf("Medium() = %q, want %q", got, want)
	}
}

func TestFull(t *testing.T) {
	got := thaidate.Full(fixedTime())
	want := "๑๒ เมษายน พ.ศ.๒๕๖๙"
	if got != want {
		t.Errorf("Full() = %q, want %q", got, want)
	}
}

func TestFormat_CustomLayout(t *testing.T) {
	got := thaidate.Format(fixedTime(), "DD-MM-YYYY")
	want := "๑๒-๐๔-๒๕๖๙"
	if got != want {
		t.Errorf("Format(DD-MM-YYYY) = %q, want %q", got, want)
	}
}

func TestMonthName(t *testing.T) {
	got := thaidate.MonthName(time.April)
	want := "เมษายน"
	if got != want {
		t.Errorf("MonthName(April) = %q, want %q", got, want)
	}
}

func TestMonthNameShort(t *testing.T) {
	got := thaidate.MonthNameShort(time.April)
	want := "เม.ย."
	if got != want {
		t.Errorf("MonthNameShort(April) = %q, want %q", got, want)
	}
}

func TestDayName(t *testing.T) {
	got := thaidate.DayName(time.Monday)
	want := "จันทร์"
	if got != want {
		t.Errorf("DayName(Monday) = %q, want %q", got, want)
	}
}
