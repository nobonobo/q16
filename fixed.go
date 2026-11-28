package q16

import (
	"strconv"
	"time"
)

// Fixed Q16.16 固定小数点数
type Fixed int32

func (v Fixed) String() string {
	return Format(v, 2)
}

var pow10 = [...]uint32{
	1,
	10,
	100,
	1000,
	10000,
	100000,
	1000000,
	10000000,
	100000000,
	1000000000,
}

// Format returns a decimal representation with n digits after the decimal point.
func Format(v Fixed, n int) string {
	if n < 0 {
		n = 0
	}
	if n >= len(pow10) {
		n = len(pow10) - 1
	}

	x := int32(v)

	neg := x < 0
	var ux uint32
	if neg {
		ux = uint32(-int64(x)) // MinInt32対応
	} else {
		ux = uint32(x)
	}

	whole := ux >> 16
	frac := ux & 0xffff

	scale := pow10[n]
	dec := (uint64(frac) * uint64(scale)) >> 16 // frac * scale / 65536

	var buf [32]byte
	b := buf[:0]

	if neg {
		b = append(b, '-')
	}

	b = strconv.AppendUint(b, uint64(whole), 10)

	if n == 0 {
		return string(b)
	}

	b = append(b, '.')

	div := uint64(scale) / 10
	for div != 0 {
		b = append(b, byte('0'+dec/div))
		dec %= div
		div /= 10
	}

	return string(b)
}

// degToRadQ32 π/180 in Q32.32 fixed point.
const degToRadQ32 = int64(74961321) // round(π/180 * 2^32)

// radToDegQ32 180/π in Q32.32 fixed point.
const radToDegQ32 = int64(246083499208) // round(180/π * 2^32)

// DegToRad degreeからradianに変換する (固定小数点数のみで高精度に計算)
func DegToRad(deg Fixed) Fixed {
	neg := deg < 0
	mag := int64(deg)
	if neg {
		mag = -mag
	}
	// rad = deg * π / 180, computed in int64 so the
	// intermediate cannot overflow for any Fixed input.
	v := (mag*degToRadQ32 + (1 << 31)) >> 32
	if neg {
		v = -v
	}
	return Fixed(v)
}

// RadToDeg radianからdegreeに変換する (固定小数点数のみで高精度に計算)
// Results beyond the Fixed range saturate.
func RadToDeg(rad Fixed) Fixed {
	neg := rad < 0
	mag := int64(rad)
	if neg {
		mag = -mag
	}
	// deg = rad * 180 / π. mag is split into whole and
	// fractional parts so every product fits in int64.
	hi := mag >> ShiftBits
	lo := mag & (Scale - 1)
	v := (hi*radToDegQ32+(1<<15))>>16 + (lo*radToDegQ32+(1<<31))>>32
	if neg {
		v = -v
	}
	if v > MaxInt32 {
		return MaxFixed
	}
	if v < MinInt32 {
		return MinFixed
	}
	return Fixed(v)
}

// FromInt int から Fixed を作成する
func FromInt(i int) Fixed {
	return Fixed(i << ShiftBits)
}

// FromFloat32 float32 から Fixed を作成する (四捨五入)
func FromFloat32(f float32) Fixed {
	return fromFloat64(float64(f))
}

func FromDuration(d time.Duration) Fixed {
	// Convert duration (nanoseconds) to Fixed (seconds) without using float.
	// time.Second = 1_000_000_000 ns.
	// Separate whole seconds and nanosecond remainder to avoid overflow.
	secs := int64(d / time.Second) // truncate toward zero
	rem := int64(d % time.Second)  // remainder, same sign as d

	// Fixed representation of whole seconds.
	result := FromInt(int(secs))

	// Convert the remainder to Fixed with rounding.
	// Scale factor is 2^16.
	const halfNs int64 = 500_000_000 // half of 1e9 for rounding
	remFixed := rem * int64(Scale)
	if rem >= 0 {
		remFixed = (remFixed + halfNs) / 1_000_000_000
	} else {
		remFixed = (remFixed - halfNs) / 1_000_000_000
	}
	return result + Fixed(remFixed)
}

// FromFloat64 float64 から Fixed を作成する (四捨五入)
func FromFloat64(f float64) Fixed {
	return fromFloat64(f)
}

// fromFloat64 rounds half away from zero, so negative
// values round symmetrically with positive ones.
func fromFloat64(f float64) Fixed {
	v := f * Scale
	if v >= 0 {
		v += 0.5
	} else {
		v -= 0.5
	}
	if v > MaxInt32 {
		return MaxFixed
	}
	if v < MinInt32 {
		return MinFixed
	}
	return Fixed(int64(v))
}

// Float32 Fixed を float32 に変換する
func (f Fixed) Float32() float32 {
	return float32(f) / Scale
}

// Float64 Fixed を float64 に変換する
func (f Fixed) Float64() float64 {
	return float64(f) / Scale
}

// Int Fixed を int に変換する
func (f Fixed) Int() int {
	return int(f >> ShiftBits)
}

// Abs |x| を計算する
func Abs(x Fixed) Fixed {
	if x < 0 {
		return -x
	}
	return x
}
