package decimal

import (
	"errors"
	"math"
	"math/big"
	"math/bits"
	"strconv"
	"strings"
)

// Decimal is an exact decimal number. The zero value is 0.
type Decimal struct {
	// Two equal numbers outside int64 hold different pointers, so == would give a wrong answer; this field makes
	// it fail to compile. It comes first, because at the end it would make the struct larger.
	_ [0]func()
	// small is the coefficient when it fits an int64; then, and only then, large is nil. A value with a given
	// scale therefore has one representation.
	small int64
	large *big.Int // read-only once created: copies of the number share it
	scale int      // >= 0
}

// ErrSyntax is returned by [Parse] for a text that is not a decimal number.
var ErrSyntax = errors.New("decimal.syntax: not a decimal number")

// Rounding says what happens to the digits that are dropped.
type Rounding uint8

const (
	// HalfAway rounds to the nearest number, a half away from zero: 2.5 to 3, -2.5 to -3. This is the rounding
	// of commercial arithmetic.
	HalfAway Rounding = iota
	// HalfEven rounds to the nearest number, a half to the even digit: 2.5 to 2, 3.5 to 4.
	HalfEven
	// Truncate drops the digits: 2.9 to 2, -2.9 to -2.
	Truncate
)

// New returns coef divided by ten to the power of scale: New(1990, 2) is 19.90. It panics when scale is negative.
func New(coef int64, scale int) Decimal {
	checkScale(scale)
	return Decimal{small: coef, scale: scale}
}

// NewBig is [New] for a coefficient of any length. It keeps a copy of coef.
func NewBig(coef *big.Int, scale int) Decimal {
	checkScale(scale)
	return fromBig(new(big.Int).Set(coef), scale)
}

func checkScale(scale int) {
	if scale < 0 {
		panic("decimal: negative scale")
	}
}

// checkRounding rejects a value outside the constants: otherwise Round and Quo would silently disagree on it.
func checkRounding(r Rounding) {
	if r > Truncate {
		panic("decimal: unknown rounding")
	}
}

// addScales adds two non-negative scales; an int overflow would give a negative scale.
func addScales(a, b int) int {
	if a > math.MaxInt-b {
		panic("decimal: scale overflow")
	}
	return a + b
}

// fromBig takes over c: the caller no longer changes it.
func fromBig(c *big.Int, scale int) Decimal {
	if c.IsInt64() {
		return Decimal{small: c.Int64(), scale: scale}
	}
	return Decimal{large: c, scale: scale}
}

// Parse reads an optional sign, digits and an optional point with digits after it; there must be a digit on at
// least one side of the point ("5." and ".5" are numbers, as in XML Schema). The scale is the number of digits
// after the point. Spaces, exponents, a decimal comma and digits outside ASCII are errors.
func Parse(s string) (Decimal, error) {
	t := s
	neg := false
	if t != "" && (t[0] == '-' || t[0] == '+') {
		neg = t[0] == '-'
		t = t[1:]
	}
	whole, frac, _ := strings.Cut(t, ".")
	if whole == "" && frac == "" || !digits(whole) || !digits(frac) {
		return Decimal{}, ErrSyntax
	}
	d := Decimal{scale: len(frac)}
	if len(strings.TrimLeft(whole, "0"))+len(frac) <= 18 { // 18 digits always fit an int64
		for _, part := range [2]string{whole, frac} {
			for i := range len(part) {
				d.small = d.small*10 + int64(part[i]-'0')
			}
		}
		if neg {
			d.small = -d.small
		}
		return d, nil
	}
	c, _ := new(big.Int).SetString(whole+frac, 10)
	if neg {
		c.Neg(c)
	}
	return fromBig(c, d.scale), nil
}

// MustParse is [Parse] for constants in programs and tests: it panics on a text that is not a number.
func MustParse(s string) Decimal {
	d, err := Parse(s)
	if err != nil {
		panic(err)
	}
	return d
}

func digits(s string) bool {
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// Scale returns the number of digits after the point.
func (d Decimal) Scale() int { return d.scale }

// Unscaled returns the coefficient: 1990 for 19.90. The result is false when it does not fit an int64.
func (d Decimal) Unscaled() (int64, bool) { return d.small, d.large == nil }

// BigUnscaled returns the coefficient as a new big.Int.
func (d Decimal) BigUnscaled() *big.Int { return new(big.Int).Set(d.coef()) }

// coef returns the coefficient, read-only.
func (d Decimal) coef() *big.Int {
	if d.large != nil {
		return d.large
	}
	return big.NewInt(d.small)
}

// Precision returns the number of digits of the coefficient: 4 for 19.90, 1 for 0.05 and for 0.
func (d Decimal) Precision() int {
	if d.large != nil {
		return len(new(big.Int).Abs(d.large).Text(10))
	}
	n := 1
	for v := d.small / 10; v != 0; v /= 10 {
		n++
	}
	return n
}

// Sign returns -1, 0 or +1.
func (d Decimal) Sign() int {
	switch {
	case d.large != nil:
		return d.large.Sign()
	case d.small < 0:
		return -1
	case d.small > 0:
		return 1
	}
	return 0
}

// IsZero reports whether d is 0.
func (d Decimal) IsZero() bool { return d.Sign() == 0 }

// Neg returns -d.
func (d Decimal) Neg() Decimal {
	if d.large == nil && d.small != -d.small || d.IsZero() { // -MinInt64 == MinInt64
		return Decimal{small: -d.small, scale: d.scale}
	}
	return fromBig(new(big.Int).Neg(d.coef()), d.scale)
}

// Abs returns the absolute value of d.
func (d Decimal) Abs() Decimal {
	if d.Sign() < 0 {
		return d.Neg()
	}
	return d
}

// Add returns d + e, with the larger of the two scales.
func (d Decimal) Add(e Decimal) Decimal {
	scale := max(d.scale, e.scale)
	if a, ok := d.smallAt(scale); ok {
		if b, ok := e.smallAt(scale); ok {
			if sum := a + b; (sum > a) == (b > 0) {
				return Decimal{small: sum, scale: scale}
			}
		}
	}
	return fromBig(new(big.Int).Add(d.at(scale), e.at(scale)), scale)
}

// Sub returns d - e, with the larger of the two scales.
func (d Decimal) Sub(e Decimal) Decimal { return d.Add(e.Neg()) }

// Mul returns d × e; the scale is the sum of the two scales. It panics when the sum does not fit an int.
func (d Decimal) Mul(e Decimal) Decimal {
	scale := addScales(d.scale, e.scale)
	if d.large == nil && e.large == nil {
		if c, ok := mul(d.small, e.small); ok {
			return Decimal{small: c, scale: scale}
		}
	}
	return fromBig(new(big.Int).Mul(d.coef(), e.coef()), scale)
}

// Quo returns d ÷ e with exactly places digits after the point. It panics when e is 0, places is negative, r is
// not one of the constants of [Rounding], or places plus the scale of e does not fit an int.
func (d Decimal) Quo(e Decimal, places int, r Rounding) Decimal {
	checkScale(places)
	checkRounding(r)
	if e.IsZero() {
		panic("decimal: division by zero")
	}
	num, den := d.coef(), e.coef()
	if shift := addScales(places, e.scale) - d.scale; shift >= 0 {
		num = new(big.Int).Mul(num, pow10(shift))
	} else {
		den = new(big.Int).Mul(den, pow10(-shift))
	}
	return fromBig(quo(num, den, r), places)
}

// Round returns d with exactly places digits after the point, adding zeros when it has fewer. A negative number
// of places rounds to tens, hundreds and so on: 1250 at -2 is 1300; the scale of the result is then 0. It panics
// when r is not one of the constants of [Rounding] or the scale minus places does not fit an int.
func (d Decimal) Round(places int, r Rounding) Decimal {
	checkRounding(r)
	if places >= d.scale {
		if c, ok := d.smallAt(places); ok {
			return Decimal{small: c, scale: places}
		}
		return fromBig(d.at(places), places)
	}
	if places < 0 && d.scale > math.MaxInt+places { // d.scale - places does not fit an int
		panic("decimal: scale overflow")
	}
	drop := d.scale - places
	var c *big.Int
	if d.large == nil && drop < len(tens) {
		q, unit := d.small/tens[drop], tens[drop]
		rest := d.small % unit
		if up(rest, unit, q, r) {
			if d.small < 0 {
				q--
			} else {
				q++
			}
		}
		if places >= 0 {
			return Decimal{small: q, scale: places}
		}
		c = big.NewInt(q)
	} else {
		c = quo(d.coef(), pow10(drop), r)
	}
	if places < 0 {
		return fromBig(c.Mul(c, pow10(-places)), 0)
	}
	return fromBig(c, places)
}

// up says whether the quotient q, with the remainder rest of a division by unit, moves away from zero;
// |rest| < unit <= 10^18, so twice the remainder fits an int64.
func up(rest, unit, q int64, r Rounding) bool {
	twice := 2 * max(rest, -rest)
	switch r {
	case HalfAway:
		return twice >= unit
	case HalfEven:
		return twice > unit || twice == unit && q%2 != 0
	}
	return false
}

// quo divides and rounds; the result is a new number.
func quo(num, den *big.Int, r Rounding) *big.Int {
	q, rest := new(big.Int).QuoRem(num, den, new(big.Int))
	if rest.Sign() == 0 || r == Truncate {
		return q
	}
	half := rest.Lsh(rest, 1).CmpAbs(den)
	if half > 0 || half == 0 && (r == HalfAway || q.Bit(0) == 1) {
		if num.Sign() == den.Sign() {
			return q.Add(q, one)
		}
		return q.Sub(q, one)
	}
	return q
}

// Cmp compares the values: -1 when d < e, 0 when they are equal, +1 when d > e. The scales do not matter.
func (d Decimal) Cmp(e Decimal) int {
	if a, b := d.Sign(), e.Sign(); a != b {
		return max(-1, min(1, a-b))
	}
	scale := max(d.scale, e.scale)
	if a, ok := d.smallAt(scale); ok {
		if b, ok := e.smallAt(scale); ok {
			switch {
			case a < b:
				return -1
			case a > b:
				return 1
			}
			return 0
		}
	}
	return d.at(scale).Cmp(e.at(scale))
}

// Equal reports whether the values are equal: 1.5 equals 1.50.
func (d Decimal) Equal(e Decimal) bool { return d.Cmp(e) == 0 }

// Normalize returns the same value with the smallest scale: 1.50 becomes 1.5, 3.00 becomes 3.
func (d Decimal) Normalize() Decimal {
	if d.large == nil {
		if d.small == 0 {
			return Decimal{}
		}
		for d.scale > 0 && d.small%10 == 0 {
			d.small /= 10
			d.scale--
		}
		return d
	}
	if d.scale == 0 {
		return d
	}
	// count the zeros in the text: dividing one digit at a time would be quadratic
	text := d.large.Text(10)
	drop := min(len(text)-len(strings.TrimRight(text, "0")), d.scale)
	if drop == 0 {
		return d
	}
	return fromBig(new(big.Int).Quo(d.large, pow10(drop)), d.scale-drop)
}

// Int64 returns the value as a whole number; the result is false when d has a fraction or does not fit.
// 42.00 is a whole number.
func (d Decimal) Int64() (int64, bool) { return d.Units(0) }

// Units returns the value counted in units of ten to the power of -places: with 2 places, 19.9 is 1990 cents.
// The result is false when the value is not a whole number of units or does not fit. It panics when places is
// negative.
func (d Decimal) Units(places int) (int64, bool) {
	checkScale(places)
	if places >= d.scale {
		return d.smallAt(places)
	}
	u := d.Round(places, Truncate)
	if u.large != nil || !u.Equal(d) {
		return 0, false
	}
	return u.small, true
}

// Float64 returns the nearest binary floating-point number, for charts and the like. Do not compute money with
// it. A number too large for a float64 gives an infinity.
func (d Decimal) Float64() float64 {
	f, _ := strconv.ParseFloat(d.String(), 64) // the only error is out of range, and then f is infinite
	return f
}

// String writes the number with a point and all the digits of its scale: "19.90", "-0.05", "3".
func (d Decimal) String() string {
	var s string
	if d.large != nil {
		s = d.large.Text(10)
	} else {
		s = strconv.FormatInt(d.small, 10)
	}
	if d.scale == 0 {
		return s
	}
	sign := ""
	if s[0] == '-' {
		sign, s = "-", s[1:]
	}
	if n := d.scale + 1 - len(s); n > 0 {
		s = strings.Repeat("0", n) + s
	}
	point := len(s) - d.scale
	return sign + s[:point] + "." + s[point:]
}

// MarshalText writes the number as [Decimal.String] does; encoding/json then holds it as a text, so no digit is
// lost.
func (d Decimal) MarshalText() ([]byte, error) { return []byte(d.String()), nil }

// UnmarshalText reads the number as [Parse] does.
func (d *Decimal) UnmarshalText(text []byte) error {
	v, err := Parse(string(text))
	if err != nil {
		return err
	}
	*d = v
	return nil
}

// smallAt returns the coefficient at a scale not below its own, when it fits an int64.
func (d Decimal) smallAt(scale int) (int64, bool) {
	k := scale - d.scale
	switch {
	case d.large != nil:
		return 0, false
	case k == 0 || d.small == 0:
		return d.small, true
	case k >= len(tens):
		return 0, false
	}
	return mul(d.small, tens[k])
}

// at returns the coefficient at a scale not below its own, read-only.
func (d Decimal) at(scale int) *big.Int {
	if scale == d.scale {
		return d.coef()
	}
	return new(big.Int).Mul(d.coef(), pow10(scale-d.scale))
}

// mul multiplies and says whether the product fits an int64.
func mul(a, b int64) (int64, bool) {
	hi, lo := bits.Mul64(magnitude(a), magnitude(b))
	switch {
	case hi != 0:
		return 0, false
	case (a < 0) != (b < 0):
		return -int64(lo), lo <= 1<<63
	}
	return int64(lo), lo < 1<<63
}

func magnitude(v int64) uint64 {
	if v < 0 {
		return -uint64(v)
	}
	return uint64(v)
}

var one = big.NewInt(1)

// tens holds the powers of ten that fit an int64.
var tens = func() (t [19]int64) {
	t[0] = 1
	for i := 1; i < len(t); i++ {
		t[i] = t[i-1] * 10
	}
	return t
}()

func pow10(n int) *big.Int {
	if n < len(tens) {
		return big.NewInt(tens[n])
	}
	return new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil)
}
