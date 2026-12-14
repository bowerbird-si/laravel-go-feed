package feed

import (
	"cmp"
	"fmt"
	"time"
)

const (
	secondsPerDay int64 = 86_400
	firstYear           = 1970
	lastYear            = 9999
	maxUnixSecs   int64 = 253_402_300_799
)

var (
	monthNames   = [12]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}
	weekdayNames = [7]string{"Thu", "Fri", "Sat", "Sun", "Mon", "Tue", "Wed"}
)

// Timestamp is a validated Gregorian UTC date and time with second precision,
// covering years 1970 through 9999 inclusive.
//
// The zero value represents 1970-01-01T00:00:00Z.
type Timestamp struct {
	secs int64
}

// TimestampFromUnix validates seconds since the Unix epoch, from 0 to
// 253402300799 inclusive.
func TimestampFromUnix(seconds int64) (Timestamp, error) {
	if seconds < 0 || seconds > maxUnixSecs {
		return Timestamp{}, ErrInvalidTimestamp
	}
	return Timestamp{secs: seconds}, nil
}

// TimestampFromYMDHMS validates a Gregorian date and UTC clock time.
// Years must be in 1970..9999, months in 1..12, days valid for that month and
// year, hours in 0..23, and minutes and seconds in 0..59.
func TimestampFromYMDHMS(year, month, day, hour, minute, second int) (Timestamp, error) {
	if year < firstYear || year > lastYear ||
		month < 1 || month > 12 ||
		day < 1 || day > monthLength(year, month) ||
		hour < 0 || hour > 23 ||
		minute < 0 || minute > 59 ||
		second < 0 || second > 59 {
		return Timestamp{}, ErrInvalidTimestamp
	}

	var preceding int64
	for m := 1; m < month; m++ {
		preceding += int64(monthLength(year, m))
	}
	days := daysFromEpoch(year) + preceding + int64(day-1)
	secs := days*secondsPerDay + int64(hour)*3600 + int64(minute)*60 + int64(second)
	return Timestamp{secs: secs}, nil
}

// TimestampFromTime converts a [time.Time] to a UTC [Timestamp] at second
// precision, truncating sub-second components. Times outside 1970-9999 UTC
// return [ErrInvalidTimestamp].
func TimestampFromTime(t time.Time) (Timestamp, error) {
	u := t.UTC()
	y := u.Year()
	if y < firstYear || y > lastYear {
		return Timestamp{}, ErrInvalidTimestamp
	}
	return TimestampFromUnix(u.Unix())
}

// Unix returns the number of seconds since 1970-01-01T00:00:00Z.
func (t Timestamp) Unix() int64 {
	return t.secs
}

// Time returns the timestamp as a UTC [time.Time].
func (t Timestamp) Time() time.Time {
	return time.Unix(t.secs, 0).UTC()
}

// RFC2822 formats an RSS date with weekday name and numeric +0000 UTC offset.
func (t Timestamp) RFC2822() string {
	year, month, day, hour, minute, second := t.parts()
	weekday := weekdayNames[(t.secs/secondsPerDay)%7]
	monthName := monthNames[month-1]
	return fmt.Sprintf("%s, %02d %s %04d %02d:%02d:%02d +0000", weekday, day, monthName, year, hour, minute, second)
}

// RFC3339 formats an Atom or JSON Feed date as RFC 3339 in UTC.
func (t Timestamp) RFC3339() string {
	year, month, day, hour, minute, second := t.parts()
	return fmt.Sprintf("%04d-%02d-%02dT%02d:%02d:%02dZ", year, month, day, hour, minute, second)
}

// String returns the RFC 3339 UTC representation of the timestamp.
func (t Timestamp) String() string {
	return t.RFC3339()
}

// Compare returns -1 if t is before other, 0 if equal, or +1 if after.
func (t Timestamp) Compare(other Timestamp) int {
	return cmp.Compare(t.secs, other.secs)
}

func (t Timestamp) parts() (year, month, day, hour, minute, second int) {
	days := t.secs / secondsPerDay
	rem := t.secs % secondsPerDay

	year = firstYear + int(days/366)
	for daysFromEpoch(year+1) <= days {
		year++
	}

	dayOffset := days - daysFromEpoch(year)
	month = 1
	for dayOffset >= int64(monthLength(year, month)) {
		dayOffset -= int64(monthLength(year, month))
		month++
	}

	return year, month, int(dayOffset) + 1, int(rem / 3600), int((rem / 60) % 60), int(rem % 60)
}

func monthLength(year, month int) int {
	switch month {
	case 2:
		if year%4 == 0 && (year%100 != 0 || year%400 == 0) {
			return 29
		}
		return 28
	case 4, 6, 9, 11:
		return 30
	default:
		return 31
	}
}

func daysFromEpoch(year int) int64 {
	return daysBeforeYear(int64(year)) - daysBeforeYear(int64(firstYear))
}

func daysBeforeYear(year int64) int64 {
	prev := year - 1
	return 365*prev + prev/4 - prev/100 + prev/400
}
