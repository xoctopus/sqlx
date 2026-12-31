package sqltime

import (
	"database/sql/driver"
	"fmt"
	"strconv"
	"strings"
	"time"
)

var (
	// DatetimeZero is the zero datetime value.
	DatetimeZero = Datetime{Timestamp: TimestampZero}
	// DatetimeUnixZero is the unix-epoch datetime value.
	DatetimeUnixZero = Datetime{Timestamp: TimestampUnixZero}
	// DatetimeEpoch is the second-precision epoch literal.
	DatetimeEpoch = "1970-01-01 00:00:00"
	// DatetimeEpochPrecision is the millisecond-precision epoch literal.
	DatetimeEpochPrecision = "1970-01-01 00:00:00.000"
)

// AsDatetime converts t to Datetime in time.Local.
func AsDatetime(t time.Time) Datetime {
	return Datetime{AsTimestamp(t)}
}

// Datetime is a datetime column value backed by Timestamp.
type Datetime struct {
	Timestamp
}

func (Datetime) DBType(driver string) string {
	switch strings.ToLower(driver) {
	case "mysql", "tidb":
		return "datetime"
	case "postgres", "pg":
		return "timestamp"
	default:
		panic("unsupported use Timestamp instead")
	}
}

func isDatetimeEpoch(t time.Time) bool {
	return t.Year() == 1970 &&
		t.Month() == time.January &&
		t.Day() == 1 &&
		t.Hour() == 0 &&
		t.Minute() == 0 &&
		t.Second() == 0 &&
		t.Nanosecond() == 0
}

func (t *Datetime) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		*t = DatetimeZero
	case time.Time:
		if v.IsZero() || isDatetimeEpoch(v) {
			*t = DatetimeZero
		} else {
			t.Time = v
		}
	case []byte:
		x, err := ParseTimestamp(string(v))
		if err != nil {
			return err
		}
		if x.Time.IsZero() || isDatetimeEpoch(x.Time) {
			*t = DatetimeZero
		} else {
			t.Time = x.Time
		}
	case string:
		x, err := ParseTimestamp(v)
		if err != nil {
			return err
		}
		if x.Time.IsZero() || isDatetimeEpoch(x.Time) {
			*t = DatetimeZero
		} else {
			t.Time = x.Time
		}
	default:
		return fmt.Errorf("cannot sql.Scan() Datetime from: %#v", v)
	}
	return nil
}

func (t Datetime) Value() (driver.Value, error) {
	if t.IsZero() {
		return DatetimeEpoch, nil
	}
	return t.Time, nil
}

func (t Datetime) IsZero() bool {
	return t.Timestamp.IsZero() || isDatetimeEpoch(t.Time)
}

func (t Datetime) String() string {
	if t.IsZero() {
		return ""
	}
	return t.Format(gConfig.output.Value())
}

func (t Datetime) MarshalText() ([]byte, error) {
	return []byte(t.String()), nil
}

func (t Datetime) MarshalJSON() ([]byte, error) {
	return []byte(strconv.Quote(t.String())), nil
}
