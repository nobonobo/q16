package q16_test

import (
	"testing"
	"time"

	"github.com/nobonobo/q16"
)

func TestFromDuration(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		d    time.Duration
		want q16.Fixed
	}{
		// test cases
		{"1 second", time.Second, q16.FromInt(1)},
		{"100ms", 100 * time.Millisecond, q16.FromFloat32(0.1)},
		{"500ms", 500 * time.Millisecond, q16.FromFloat32(0.5)},
		{"1.5s", 1500 * time.Millisecond, q16.FromFloat32(1.5)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := q16.FromDuration(tt.d)
			if got != tt.want {
				t.Errorf("FromDuration() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFromFloatNegativeRounding(t *testing.T) {
	// Negative values must round symmetrically with
	// positive ones (half away from zero).
	for _, f := range []float64{0.1, 1.5, 2.5, 3.7, 123.456} {
		if got, want := q16.FromFloat64(-f), -q16.FromFloat64(f); got != want {
			t.Errorf("FromFloat64(%v) = %v, want %v", -f, got, want)
		}
		if got, want := q16.FromFloat32(float32(-f)), -q16.FromFloat32(float32(f)); got != want {
			t.Errorf("FromFloat32(%v) = %v, want %v", -f, got, want)
		}
	}
}

func TestFormatDigits(t *testing.T) {
	v := q16.FromFloat64(0.123456789) // 0.1234588623046875 in Q16.16
	if got, want := q16.Format(v, 9), "0.123458862"; got != want {
		t.Errorf("Format(v, 9) = %q, want %q", got, want)
	}
	if got, want := q16.Format(v, 6), "0.123458"; got != want {
		t.Errorf("Format(v, 6) = %q, want %q", got, want)
	}
	w := q16.FromFloat64(1.99999) // 1.9999847412109375 in Q16.16
	if got, want := q16.Format(w, 5), "1.99998"; got != want {
		t.Errorf("Format(w, 5) = %q, want %q", got, want)
	}
}

func TestDegRadLargeRange(t *testing.T) {
	// Conversions must stay correct beyond the range
	// where a Q16.16 intermediate would overflow, and
	// saturate when the result itself is out of range.
	if got := q16.RadToDeg(q16.FromInt(200)); got < q16.FromFloat64(11459.15) || got > q16.FromFloat64(11459.16) {
		t.Errorf("RadToDeg(200) = %v, want about 11459.1559", got.Float64())
	}
	if got := q16.RadToDeg(q16.FromInt(1000)); got != q16.MaxFixed {
		t.Errorf("RadToDeg(1000) = %v, want MaxFixed (saturated)", got.Float64())
	}
	if got := q16.DegToRad(q16.FromInt(20000)); got < q16.FromFloat64(349.06) || got > q16.FromFloat64(349.07) {
		t.Errorf("DegToRad(20000) = %v, want about 349.0659", got.Float64())
	}
	if got := q16.DegToRad(q16.FromInt(-20000)); got > q16.FromFloat64(-349.06) || got < q16.FromFloat64(-349.07) {
		t.Errorf("DegToRad(-20000) = %v, want about -349.0659", got.Float64())
	}
}
