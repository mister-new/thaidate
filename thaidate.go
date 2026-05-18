package thaidate

import (
	"fmt"
	"strings"
	"time"
)

// Thai digit runes: ๐๑๒๓๔๕๖๗๘๙
var thaiDigits = [10]rune{'๐', '๑', '๒', '๓', '๔', '๕', '๖', '๗', '๘', '๙'}

// Thai month names (1-indexed)
var thaiMonths = [13]string{
	"",
	"มกราคม", "กุมภาพันธ์", "มีนาคม",
	"เมษายน", "พฤษภาคม", "มิถุนายน",
	"กรกฎาคม", "สิงหาคม", "กันยายน",
	"ตุลาคม", "พฤศจิกายน", "ธันวาคม",
}

// Thai month abbreviations (1-indexed)
var thaiMonthsShort = [13]string{
	"",
	"ม.ค.", "ก.พ.", "มี.ค.",
	"เม.ย.", "พ.ค.", "มิ.ย.",
	"ก.ค.", "ส.ค.", "ก.ย.",
	"ต.ค.", "พ.ย.", "ธ.ค.",
}

// Thai day names (Sunday=0 .. Saturday=6)
var thaiDays = [7]string{
	"อาทิตย์", "จันทร์", "อังคาร",
	"พุธ", "พฤหัสบดี", "ศุกร์", "เสาร์",
}

// Thai day abbreviations
var thaiDaysShort = [7]string{
	"อา.", "จ.", "อ.", "พ.", "พฤ.", "ศ.", "ส.",
}

// buddhistYear converts a Gregorian year to Buddhist Era year.
func buddhistYear(year int) int {
	return year + 543
}

// ToThaiDigits converts an integer to a string using Thai numerals (๐-๙).
// e.g. 2569 → "๒๕๖๙"
func ToThaiDigits(n int) string {
	s := fmt.Sprintf("%d", n)
	var b strings.Builder
	for _, c := range s {
		b.WriteRune(thaiDigits[c-'0'])
	}
	return b.String()
}

// ToThaiDigitsPadded converts an integer to Thai numerals with zero-padding to the given width.
// e.g. ToThaiDigitsPadded(5, 2) → "๐๕"
func ToThaiDigitsPadded(n, width int) string {
	s := fmt.Sprintf("%0*d", width, n)
	var b strings.Builder
	for _, c := range s {
		b.WriteRune(thaiDigits[c-'0'])
	}
	return b.String()
}

// MonthName returns the full Thai month name for the given time.Month.
// e.g. time.April → "เมษายน"
func MonthName(m time.Month) string {
	if m < 1 || int(m) > 12 {
		return ""
	}
	return thaiMonths[m]
}

// MonthNameShort returns the abbreviated Thai month name.
// e.g. time.April → "เม.ย."
func MonthNameShort(m time.Month) string {
	if m < 1 || int(m) > 12 {
		return ""
	}
	return thaiMonthsShort[m]
}

// DayName returns the Thai day name for the given time.Weekday.
// e.g. time.Monday → "จันทร์"
func DayName(d time.Weekday) string {
	return thaiDays[d]
}

// DayNameShort returns the abbreviated Thai day name.
// e.g. time.Monday → "จ."
func DayNameShort(d time.Weekday) string {
	return thaiDaysShort[d]
}

// Format formats a time.Time using a custom layout string.
// Supported tokens:
//
//	YYYY  - Buddhist year in Thai digits  (๒๕๖๙)
//	YY    - Buddhist year last 2 digits in Thai digits (๖๙)
//	CCYY  - Buddhist year in Arabic digits (2569)
//	MMMM  - Full Thai month name (เมษายน)
//	MMM   - Short Thai month name (เม.ย.)
//	MM    - Month number in Thai digits, zero-padded (๐๔)
//	M     - Month number in Thai digits (๔)
//	DD    - Day in Thai digits, zero-padded (๐๗)
//	D     - Day in Thai digits (๗)
//	dd    - Arabic day zero-padded (07)
//	d     - Arabic day (7)
//	WWWW  - Full Thai day of week (จันทร์)
//	WWW   - Short Thai day of week (จ.)
//
// Example layout: "วันWWWW ที่ D MMMM พ.ศ.YYYY"
func Format(t time.Time, layout string) string {
	year := buddhistYear(t.Year())
	month := t.Month()
	day := t.Day()
	weekday := t.Weekday()

	r := layout
	// Arabic year — ต้องมาก่อน YYYY/YY เพราะ YY ซ้อนอยู่ใน CCYY
	r = strings.ReplaceAll(r, "CCYY", fmt.Sprintf("%d", year))
	r = strings.ReplaceAll(r, "CY", fmt.Sprintf("%02d", year%100))
	// Thai year
	r = strings.ReplaceAll(r, "YYYY", ToThaiDigits(year))
	r = strings.ReplaceAll(r, "YY", ToThaiDigits(year%100))
	// Thai month — MMMM, MMM, MM, M ยาวก่อนสั้น
	r = strings.ReplaceAll(r, "MMMM", thaiMonths[month])
	r = strings.ReplaceAll(r, "MMM", thaiMonthsShort[month])
	r = strings.ReplaceAll(r, "MM", ToThaiDigitsPadded(int(month), 2))
	r = strings.ReplaceAll(r, "M", ToThaiDigits(int(month)))
	// Arabic month
	r = strings.ReplaceAll(r, "mm", fmt.Sprintf("%02d", int(month)))
	r = strings.ReplaceAll(r, "m", fmt.Sprintf("%d", int(month)))
	// Thai day
	r = strings.ReplaceAll(r, "DD", ToThaiDigitsPadded(day, 2))
	r = strings.ReplaceAll(r, "D", ToThaiDigits(day))
	// Arabic day
	r = strings.ReplaceAll(r, "dd", fmt.Sprintf("%02d", day))
	r = strings.ReplaceAll(r, "d", fmt.Sprintf("%d", day))
	// Day of week
	r = strings.ReplaceAll(r, "WWWW", thaiDays[weekday])
	r = strings.ReplaceAll(r, "WWW", thaiDaysShort[weekday])
	return r
}

// --- Convenience formatters ---

// Long returns the long Thai date format.
// e.g. "วันจันทร์ ที่ ๑๒ เมษายน พ.ศ.๒๕๖๙"
func Long(t time.Time) string {
	return Format(t, "วันWWWW ที่ D MMMM พ.ศ.YYYY")
}

// Short returns a short Thai date format with Thai digits.
// sep is the separator between day, month, and year (e.g. "/", "-", ".").
// yearDigits is the number of year digits to display (2 or 4).
//
// Example:
//
//	Short(t, "/", 4) // "๑๒/๐๔/๒๕๖๙"
//	Short(t, "/", 2) // "๑๒/๐๔/๖๙"
func Short(t time.Time, sep string, yearDigits int) string {
	yearToken := "YYYY"
	if yearDigits == 2 {
		yearToken = "YY"
	}
	template := fmt.Sprintf("DD%sMM%s%s", sep, sep, yearToken)
	return Format(t, template)
}

// ShortArabic returns the short Thai date format with Arabic digits (Buddhist year).
// e.g. "12/04/2569"
// ShortArabic returns a short Thai date format with Arabic digits (Buddhist year).
// sep is the separator between day, month, and year (e.g. "/", "-", ".").
// yearDigits is the number of year digits to display (2 or 4).
//
// Example:
//
//	Short(t, "/", 4) // "12/04/2569"
//	Short(t, "/", 2) // "12/04/69"
func ShortArabic(t time.Time, sep string, yearDigits int) string {
	yearToken := "CCYY"
	if yearDigits == 2 {
		yearToken = "CY" // Arabic 2-digit
	}
	template := fmt.Sprintf("dd%smm%s%s", sep, sep, yearToken)
	return Format(t, template)
}

// Medium returns a medium Thai date format.
// e.g. "๑๒ เม.ย. ๒๕๖๙"
func Medium(t time.Time) string {
	return Format(t, "D MMM YYYY")
}

// Full returns a full Thai date format without day-of-week.
// e.g. "๑๒ เมษายน พ.ศ.๒๕๖๙"
func Full(t time.Time) string {
	return Format(t, "D MMMM พ.ศ.YYYY")
}
