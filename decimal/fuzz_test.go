package decimal

import (
	"regexp"
	"testing"
)

var number = regexp.MustCompile(`^[+-]?([0-9]+(\.[0-9]*)?|\.[0-9]+)$`)

// FuzzParse: Parse accepts exactly the texts the expression describes, and an accepted number reads back the same.
// REQ: DEC-001 DEC-002
func FuzzParse(f *testing.F) {
	for _, s := range []string{"", "0", "-0.00", "+1.5", "5.", ".5", ".", "1e5", "9223372036854775808", "-9223372036854775808", "1\n", "00000000000000000000001.0"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		d, err := Parse(s)
		if (err == nil) != (number.MatchString(s) && s[len(s)-1] != '\n') {
			t.Fatalf("Parse(%q): %v", s, err)
		}
		if err != nil {
			return
		}
		check(t, d)
		if back, err := Parse(d.String()); err != nil || back.String() != d.String() || !back.Equal(d) {
			t.Fatalf("%q reads as %s and back as %s, %v", s, d, back, err)
		}
	})
}

// FuzzArithmetic checks every operation against arithmetic on fractions.
// REQ: DEC-003 DEC-004 DEC-005 DEC-006
func FuzzArithmetic(f *testing.F) {
	f.Add("1.50", "-3", int8(2), uint8(0))
	f.Add("9223372036854775807", "0.1", int8(-3), uint8(1))
	f.Add("-9223372036854775808", "-1", int8(0), uint8(2))
	f.Add("2.5", "0.00000000000000000002", int8(0), uint8(1))
	f.Fuzz(func(t *testing.T, a, b string, places int8, mode uint8) {
		if len(a) > 200 || len(b) > 200 {
			return
		}
		x, err := Parse(a)
		if err != nil {
			return
		}
		y, err := Parse(b)
		if err != nil {
			return
		}
		compareWithRationals(t, x, y, int(places), Rounding(mode%3))
	})
}
