// Package datetime contains the date/time types used by the Facturama JSON API.
//
// The .NET SDK serializes System.DateTime values without a time zone
// ("2006-01-02T15:04:05") and System.DateTimeOffset values in RFC 3339 format.
// Local and Offset mirror those two behaviours while keeping the underlying
// time.Time available through the embedded field.
package datetime

import (
	"bytes"
	"encoding/json"
	"fmt"
	"time"
)

// LocalLayout is the layout used for DateTime values without a time zone.
const LocalLayout = "2006-01-02T15:04:05"

// Local is a date-time without time zone information (C# DateTime).
type Local struct {
	time.Time
}

// MarshalJSON formats the value as "2006-01-02T15:04:05" (zero values included, like .NET).
func (d Local) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.Time.Format(LocalLayout))
}

// UnmarshalJSON accepts values with or without a time zone.
func (d *Local) UnmarshalJSON(b []byte) error {
	if bytes.Equal(b, []byte("null")) {
		d.Time = time.Time{}
		return nil
	}
	t, err := parse(b)
	if err != nil {
		return err
	}
	d.Time = t
	return nil
}

// Offset is a date-time with a UTC offset (C# DateTimeOffset).
type Offset struct {
	time.Time
}

// MarshalJSON formats the value as RFC 3339.
func (d Offset) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.Time.Format(time.RFC3339))
}

// UnmarshalJSON accepts RFC 3339 values and values without a zone.
func (d *Offset) UnmarshalJSON(b []byte) error {
	if bytes.Equal(b, []byte("null")) {
		d.Time = time.Time{}
		return nil
	}
	t, err := parse(b)
	if err != nil {
		return err
	}
	d.Time = t
	return nil
}

var layouts = []string{
	time.RFC3339Nano,
	time.RFC3339,
	"2006-01-02T15:04:05.999999999",
	"2006-01-02T15:04:05",
	"2006-01-02T15:04",
	"2006-01-02 15:04:05",
	"2006-01-02",
}

func parse(b []byte) (time.Time, error) {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return time.Time{}, err
	}
	if s == "" {
		return time.Time{}, nil
	}
	for _, l := range layouts {
		if t, err := time.ParseInLocation(l, s, time.Local); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("datetime: cannot parse %q", s)
}
