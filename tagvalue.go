package textemplate

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// appendTagValue appends the value of the tag to dst and returns the extended slice.
// Dots in the tag are used to look up nested maps.
// It returns false if the tag was not found in m.
func appendTagValue(dst []byte, m map[string]any, tag string) (b []byte, found bool) {
	if m == nil {
		return dst, false
	}
	if b, a, found := strings.Cut(tag, "."); found {
		if mm, ok := m[b].(map[string]any); ok {
			return appendTagValue(dst, mm, a)
		}
		return dst, false
	}
	value, ok := m[tag]
	if !ok {
		return dst, false
	}
	switch v := value.(type) {
	case string:
		b = append(dst, []byte(v)...)
	case []byte:
		b = append(dst, v...)
	case bool:
		b = strconv.AppendBool(dst, v)
	case int:
		b = strconv.AppendInt(dst, int64(v), 10)
	case int8:
		b = strconv.AppendInt(dst, int64(v), 10)
	case int16:
		b = strconv.AppendInt(dst, int64(v), 10)
	case int32:
		b = strconv.AppendInt(dst, int64(v), 10)
	case int64:
		b = strconv.AppendInt(dst, v, 10)
	case float32:
		b = strconv.AppendFloat(dst, float64(v), 'g', -1, 32)
	case float64:
		b = strconv.AppendFloat(dst, float64(v), 'g', -1, 64)
	case uint:
		b = strconv.AppendUint(dst, uint64(v), 10)
	case uint8:
		b = strconv.AppendUint(dst, uint64(v), 10)
	case uint16:
		b = strconv.AppendUint(dst, uint64(v), 10)
	case uint32:
		b = strconv.AppendUint(dst, uint64(v), 10)
	case uint64:
		b = strconv.AppendUint(dst, v, 10)
	case complex64:
		b = appendComplex(dst, complex128(v), 'g', -1, 32)
	case complex128:
		b = appendComplex(dst, complex128(v), 'g', -1, 64)
	case interface{ String() string }:
		b = append(dst, []byte(v.String())...)
	case interface{ Bytes() []byte }:
		b = append(dst, v.Bytes()...)
	case interface{ Append([]byte) []byte }:
		b = v.Append(dst)
	case func() []byte:
		b = append(dst, v()...)
	case func() string:
		b = append(dst, v()...)
	default:
		b = fmt.Append(dst, v) // Fallback to "%v"
	}
	return b, true
}

// appendComplex appends the string form of the complex number c to dst.
// The output is the same as [strconv.FormatComplex] and [fmt.Sprint].
// bitSize is the size of each of the real and imaginary parts (32 or 64).
// It can be removed once strconv provides an equivalent function.
func appendComplex(dst []byte, c complex128, fmt byte, prec int, bitSize int) []byte {
	dst = append(dst, '(')
	dst = strconv.AppendFloat(dst, real(c), fmt, prec, bitSize)
	// The imaginary part always needs a sign.
	// AppendFloat adds a sign to negative values (including -0 and -Inf)
	// and to +Inf, but not to non-negative finite values and NaN
	// (regardless of the sign bit of NaN).
	// Append '+' for the latter cases.
	im := imag(c)
	if math.IsNaN(im) || (!math.Signbit(im) && !math.IsInf(im, 1)) {
		dst = append(dst, '+')
	}
	dst = strconv.AppendFloat(dst, im, fmt, prec, bitSize)
	dst = append(dst, 'i', ')')
	return dst
}
