# thaidate

Go package สำหรับแปลง `time.Time` เป็นวันที่ภาษาไทย พร้อมตัวเลขไทย และปี พ.ศ.

## ติดตั้ง

```bash
go get github.com/mister-new/thaidate
```

## การใช้งาน

```go
import (
    "time"
    "github.com/mister-new/thaidate"
)

t := time.Date(2026, time.April, 12, 0, 0, 0, 0, time.Local)

thaidate.Long(t)         // "วันจันทร์ ที่ ๑๒ เมษายน พ.ศ.๒๕๖๙"
thaidate.Full(t)         // "๑๒ เมษายน พ.ศ.๒๕๖๙"
thaidate.Medium(t)       // "๑๒ เม.ย. ๒๕๖๙"
thaidate.Short(t)        // "๑๒/๐๔/๒๕๖๙"
thaidate.ShortArabic(t)  // "12/04/2569"
```

## Custom Format

ใช้ `Format()` พร้อม layout tokens:

| Token | คำอธิบาย                       | ตัวอย่าง        |
|-------|-------------------------------|---------------|
| YYYY  | ปี พ.ศ. เลขไทย                 | ๒๕๖๙          |
| YY    | ปี พ.ศ. 2 หลัก เลขไทย           | ๖๙            |
| CCYY  | ปี พ.ศ. เลข Arabic             | 2569          |
| MMMM  | ชื่อเดือนเต็ม                     | เมษายน        |
| MMM   | ชื่อเดือนย่อ                      | เม.ย.         |
| MM    | เดือน เลขไทย zero-padded       | ๐๔            |
| M     | เดือน เลขไทย                   | ๔             |
| DD    | วันที่ เลขไทย zero-padded        | ๐๗            |
| D     | วันที่ เลขไทย                    | ๗             |
| dd    | วันที่ Arabic zero-padded        | 07            |
| d     | วันที่ Arabic                    | 7             |
| WWWW  | ชื่อวันเต็ม                       | จันทร์          |
| WWW   | ชื่อวันย่อ                        | จ.            |

```go
thaidate.Format(t, "DD-MM-YYYY")             // "๑๒-๐๔-๒๕๖๙"
thaidate.Format(t, "วันWWWW ที่ D MMMM CCYY พ.ศ.") // "วันจันทร์ ที่ ๑๒ เมษายน 2569 พ.ศ."
thaidate.Format(t, "d/M/CCYY")              // "12/4/2569"
```

## Helper Functions

```go
thaidate.ToThaiDigits(2569)          // "๒๕๖๙"
thaidate.ToThaiDigitsPadded(4, 2)    // "๐๔"
thaidate.MonthName(time.April)       // "เมษายน"
thaidate.MonthNameShort(time.April)  // "เม.ย."
thaidate.DayName(time.Monday)        // "จันทร์"
thaidate.DayNameShort(time.Monday)   // "จ."
```

## รัน Tests

```bash
go test ./...
```
