package datetime

import (
	"encoding/json"
	"testing"
	"time"
)

func TestLocalRoundTrip(t *testing.T) {
	in := Local{Time: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)}
	b, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != `"2026-01-02T03:04:05"` {
		t.Fatalf("got %s", b)
	}
	var out Local
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	if !out.Equal(in.Time) {
		t.Fatalf("round trip mismatch: %v", out.Time)
	}
}

func TestLocalAcceptsZone(t *testing.T) {
	var out Local
	if err := json.Unmarshal([]byte(`"2026-01-02T03:04:05Z"`), &out); err != nil {
		t.Fatal(err)
	}
	if out.Year() != 2026 {
		t.Fatalf("unexpected year %d", out.Year())
	}
}

func TestOffsetFormat(t *testing.T) {
	loc := time.FixedZone("MX", -6*3600)
	b, err := json.Marshal(Offset{Time: time.Date(2026, 5, 6, 7, 8, 9, 0, loc)})
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != `"2026-05-06T07:08:09-06:00"` {
		t.Fatalf("got %s", b)
	}
}

func TestNullAndInvalid(t *testing.T) {
	var out Local
	if err := json.Unmarshal([]byte(`null`), &out); err != nil || !out.IsZero() {
		t.Fatalf("null must decode to zero: %v", err)
	}
	if err := json.Unmarshal([]byte(`"no es fecha"`), &out); err == nil {
		t.Fatal("invalid date must fail")
	}
}
