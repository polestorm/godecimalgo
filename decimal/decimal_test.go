package decimal

import (
	"encoding/json"
	"errors"
	"math"
	"math/big"
	"math/rand/v2"
	"reflect"
	"strings"
	"testing"
)

// REQ: DEC-001 DEC-002
func TestParse(t *testing.T) {
	long := strings.Repeat("9", 300)
	for in, want := range map[string]string{
		"0": "0", "-0": "0", "-0.00": "0.00", "+1.50": "1.50", "5.": "5", ".5": "0.5", "-.05": "-0.05",
		"007.10": "7.10", "9223372036854775807": "9223372036854775807", "9223372036854775808": "9223372036854775808",
		"-9223372036854775808": "-9223372036854775808", "-9223372036854775809": "-9223372036854775809",
		"0.0000000000000000001": "0.0000000000000000001", long + "." + long: long + "." + long,
		strings.Repeat("0", 40) + "1.0": "1.0",
	} {
		d, err := Parse(in)
		if err != nil || d.String() != want {
			t.Errorf("Parse(%q) = %s, %v; want %s", in, d, err, want)
		}
		check(t, d)
	}
	for _, in := range []string{"", "-", "+", ".", "-.", "1e5", "1,5", "--1", "1.-5", "1.2.3", " 1", "1 ", "abc", "٣", "0x1", "1_0"} {
		if d, err := Parse(in); !errors.Is(err, ErrSyntax) || !reflect.DeepEqual(d, Decimal{}) {
			t.Errorf("Parse(%q) = %s, %v; want ErrSyntax", in, d, err)
		}
	}
	defer func() {
		if recover() == nil {
			t.Error("MustParse did not panic")
		}
	}()
	MustParse("x")
}

// check guards the invariant: the coefficient is large only when it does not fit an int64.
func check(t *testing.T, d Decimal) {
	t.Helper()
	if d.scale < 0 || d.large != nil && (d.large.IsInt64() || d.small != 0) {
		t.Errorf("broken representation %#v", d)
	}
}

// REQ: DEC-003 DEC-004 DEC-005
func TestArithmetic(t *testing.T) {
	p := MustParse
	for _, c := range []struct {
		name string
		got  Decimal
		want string
	}{
		{"add", p("0.1").Add(p("0.2")), "0.3"},
		{"add keeps the scale", p("1.50").Add(p("0.5")), "2.00"},
		{"add over int64", p("9223372036854775807").Add(p("1")), "9223372036854775808"},
		{"back into int64", p("9223372036854775808").Sub(p("1")), "9223372036854775807"},
		{"sub", p("1").Sub(p("1.07")), "-0.07"},
		{"sub of the smallest", p("0").Sub(p("-9223372036854775808")), "9223372036854775808"},
		{"neg of the smallest", p("-9223372036854775808").Neg(), "9223372036854775808"},
		{"neg to the smallest", p("9223372036854775808").Neg(), "-9223372036854775808"},
		{"abs", p("-1.20").Abs(), "1.20"},
		{"mul", p("1.50").Mul(p("2.0")), "3.000"},
		{"mul over int64", p("4294967296").Mul(p("4294967296")), "18446744073709551616"},
		{"mul to the smallest", p("-4294967296").Mul(p("2147483648")), "-9223372036854775808"},
		{"quo", p("2").Quo(p("3"), 10, HalfAway), "0.6666666667"},
		{"quo negative", p("-2").Quo(p("3"), 4, HalfAway), "-0.6667"},
		{"quo half", p("1").Quo(p("8"), 2, HalfAway), "0.13"},
		{"quo half even", p("1").Quo(p("8"), 2, HalfEven), "0.12"},
		{"quo truncated", p("-1").Quo(p("8"), 2, Truncate), "-0.12"},
		{"quo of a long scale", p("0.123456").Quo(p("1"), 2, HalfAway), "0.12"},
		{"quo that did not fit a sform field", p("10000000000").Quo(p("7"), 10, HalfAway), "1428571428.5714285714"},
		{"round", p("2.345").Round(2, HalfAway), "2.35"},
		{"round negative", p("-2.5").Round(0, HalfAway), "-3"},
		{"round even", p("2.5").Round(0, HalfEven), "2"},
		{"round odd", p("3.5").Round(0, HalfEven), "4"},
		{"round over the half", p("2.501").Round(0, HalfEven), "3"},
		{"round truncated", p("-2.9").Round(0, Truncate), "-2"},
		{"round adds zeros", p("3").Round(2, HalfAway), "3.00"},
		{"round to hundreds", p("1250").Round(-2, HalfAway), "1300"},
		{"round to nothing", p("4").Round(-1, HalfAway), "0"},
		{"round a far place", p("5").Round(-30, HalfAway), "0"},
		{"round the largest", p("9223372036854775807").Round(-18, HalfAway), "9000000000000000000"},
		{"round over int64", p("9999999999999999999.5").Round(0, HalfAway), "10000000000000000000"},
		{"normalize", p("1.50").Normalize(), "1.5"},
		{"normalize whole", p("100.00").Normalize(), "100"},
		{"normalize zero", p("0.00").Normalize(), "0"},
		{"normalize long", p("12345678901234567890.1200").Normalize(), "12345678901234567890.12"},
		{"zero value", Decimal{}.Add(Decimal{}), "0"},
	} {
		if c.got.String() != c.want {
			t.Errorf("%s: got %s, want %s", c.name, c.got, c.want)
		}
		check(t, c.got)
	}
}

// REQ: DEC-006 DEC-007
func TestQueries(t *testing.T) {
	p := MustParse
	if !p("1.5").Equal(p("1.50")) || p("-1").Cmp(p("0.5")) != -1 || p("2").Cmp(p("-3")) != 1 || p("0.00").Cmp(p("0")) != 0 ||
		p("9223372036854775808").Cmp(p("9223372036854775807")) != 1 || p("1").Cmp(p("0."+strings.Repeat("9", 50))) != 1 {
		t.Error("Cmp")
	}
	for _, c := range []struct {
		d      string
		places int
		want   int64
		ok     bool
	}{
		{"42.00", 0, 42, true}, {"42.5", 0, 0, false}, {"19.9", 2, 1990, true}, {"19.900", 2, 1990, true},
		{"19.901", 2, 0, false}, {"9223372036854775807", 0, math.MaxInt64, true}, {"-9223372036854775808", 0, math.MinInt64, true},
		{"9223372036854775808", 0, 0, false}, {"92233720368547758.08", 2, 0, false}, {"0", 40, 0, true}, {"1", 40, 0, false},
	} {
		if v, ok := p(c.d).Units(c.places); v != c.want || ok != c.ok {
			t.Errorf("Units(%s, %d) = %d, %v", c.d, c.places, v, ok)
		}
	}
	for s, want := range map[string]int{"0": 1, "0.05": 1, "19.90": 4, "-9223372036854775808": 19, "100000000000000000000": 21} {
		if got := p(s).Precision(); got != want {
			t.Errorf("Precision(%s) = %d, want %d", s, got, want)
		}
	}
	if v, ok := p("-19.90").Unscaled(); v != -1990 || !ok || p("-19.90").Scale() != 2 {
		t.Error("Unscaled")
	}
	if _, ok := p("9223372036854775808").Unscaled(); ok {
		t.Error("Unscaled of a long number")
	}
	if p("0.1").Float64() != 0.1 || !math.IsInf(p("-1"+strings.Repeat("0", 400)).Float64(), -1) {
		t.Error("Float64")
	}
}

// A number does not change when what it took or gave away changes.
// REQ: DEC-008
func TestImmutable(t *testing.T) {
	c, _ := new(big.Int).SetString("123456789012345678901234567890", 10)
	d := NewBig(c, 5)
	want := d.String()
	c.SetInt64(1)
	d.BigUnscaled().SetInt64(2)
	d.Add(New(1, 0))
	d.Neg()
	d.Normalize()
	d.Round(-3, HalfAway)
	d.Quo(New(3, 0), 2, HalfAway)
	if d.String() != want {
		t.Errorf("changed from %s to %s", want, d)
	}
	if one.Int64() != 1 {
		t.Error("the shared constant changed")
	}
}

// The operator == does not compile on decimals, and reflect.DeepEqual sees the same value with the same scale as
// equal, whichever way it was made.
// REQ: DEC-012
func TestComparison(t *testing.T) {
	if reflect.TypeFor[Decimal]().Comparable() {
		t.Error("Decimal is comparable with ==")
	}
	p := MustParse
	for _, c := range [][2]Decimal{
		{p("9223372036854775808").Sub(p("1")), p("9223372036854775807")},
		{p("9223372036854775807").Add(p("1")), p("9223372036854775808")},
		{p("9223372036854775808").Neg(), p("-9223372036854775808")},
		{p("92233720368547758080").Quo(p("10"), 0, HalfAway), p("9223372036854775808")},
		{NewBig(big.NewInt(5), 1), New(5, 1)},
	} {
		if !reflect.DeepEqual(c[0], c[1]) {
			t.Errorf("%s has two representations", c[0])
		}
	}
	if reflect.DeepEqual(p("1.5"), p("1.50")) {
		t.Error("the scale is lost")
	}
}

// REQ: DEC-009
func TestText(t *testing.T) {
	type row struct{ Price Decimal }
	b, err := json.Marshal(row{MustParse("19.90")})
	if err != nil || string(b) != `{"Price":"19.90"}` {
		t.Fatalf("%s, %v", b, err)
	}
	var back row
	if err := json.Unmarshal(b, &back); err != nil || back.Price.String() != "19.90" {
		t.Errorf("%v, %v", back, err)
	}
	if err := json.Unmarshal([]byte(`{"Price":"x"}`), &back); !errors.Is(err, ErrSyntax) || back.Price.String() != "19.90" {
		t.Errorf("a bad text: %v, %v", back, err)
	}
}

// REQ: DEC-010
func TestPanics(t *testing.T) {
	for name, f := range map[string]func(){
		"scale":                    func() { New(1, -1) },
		"big scale":                func() { NewBig(big.NewInt(1), -1) },
		"zero":                     func() { New(1, 0).Quo(New(0, 2), 2, HalfAway) },
		"places":                   func() { New(1, 0).Quo(New(1, 0), -1, HalfAway) },
		"units":                    func() { New(1, 0).Units(-1) },
		"rounding":                 func() { New(25, 1).Round(0, Rounding(9)) },
		"rounding, no digits lost": func() { New(25, 1).Round(3, Rounding(9)) },
		"quo rounding":             func() { New(1, 0).Quo(New(8, 0), 2, Rounding(9)) },
		"mul scale":                func() { New(1, math.MaxInt).Mul(New(1, 1)) },
		"quo scale":                func() { New(1, 0).Quo(New(1, 1), math.MaxInt, HalfAway) },
		"round scale":              func() { New(1, 1).Round(math.MinInt, HalfAway) },
		"round scale, max":         func() { New(1, math.MaxInt).Round(-1, HalfAway) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: no panic", name)
				}
			}()
			f()
		}()
	}
}

// Numbers of up to 18 digits are computed without allocating.
// REQ: DEC-011
func TestSmallDoesNotAllocate(t *testing.T) {
	a, b := MustParse("1234567.89"), MustParse("-0.125")
	var out Decimal
	if n := testing.AllocsPerRun(100, func() {
		out = a.Add(b).Mul(b).Round(2, HalfAway).Normalize()
		_ = out.Cmp(a)
	}); n != 0 {
		t.Errorf("%v allocations", n)
	}
}

// random gives numbers gathered around the limits of int64, where the representation changes.
func random(r *rand.Rand) Decimal {
	c := big.NewInt(r.Int64())
	switch r.IntN(4) {
	case 0:
		c.SetInt64(int64(r.IntN(2001) - 1000))
	case 1:
		c.Mul(c, big.NewInt(r.Int64()))
	case 2:
		c.SetUint64(1<<63 + uint64(r.IntN(5)) - 2)
	}
	if r.IntN(2) == 0 {
		c.Neg(c)
	}
	return NewBig(c, r.IntN(25))
}

// REQ: DEC-003 DEC-004 DEC-005 DEC-006
func TestAgainstRationals(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 50_000 {
		compareWithRationals(t, random(r), random(r), r.IntN(60)-20, Rounding(r.IntN(3)))
		if t.Failed() {
			return
		}
	}
}

func rat(d Decimal) *big.Rat {
	v, ok := new(big.Rat).SetString(d.String())
	if !ok {
		panic("not a rational: " + d.String())
	}
	return v
}

// compareWithRationals checks the operations against independent arithmetic on math/big.Rat fractions.
func compareWithRationals(t *testing.T, a, b Decimal, places int, mode Rounding) {
	t.Helper()
	x, y := rat(a), rat(b)
	exact := func(name string, got Decimal, want *big.Rat) {
		t.Helper()
		check(t, got)
		if rat(got).Cmp(want) != 0 {
			t.Errorf("%s(%s, %s) = %s, want %s", name, a, b, got, want)
		}
	}
	exact("Add", a.Add(b), new(big.Rat).Add(x, y))
	exact("Sub", a.Sub(b), new(big.Rat).Sub(x, y))
	exact("Mul", a.Mul(b), new(big.Rat).Mul(x, y))
	exact("Neg", a.Neg(), new(big.Rat).Neg(x))
	exact("Abs", a.Abs(), new(big.Rat).Abs(x))
	n := a.Normalize()
	exact("Normalize", n, x)
	if n.scale > 0 && strings.HasSuffix(n.String(), "0") {
		t.Errorf("Normalize(%s) = %s", a, n)
	}
	if a.Cmp(b) != x.Cmp(y) || a.Equal(b) != (x.Cmp(y) == 0) || a.Sign() != x.Sign() {
		t.Errorf("Cmp(%s, %s) = %d", a, b, a.Cmp(b))
	}
	if back, err := Parse(a.String()); err != nil || back.String() != a.String() || back.scale != a.scale {
		t.Errorf("Parse(%s) = %s, %v", a, back, err)
	}
	if v, ok := a.Int64(); ok != (x.IsInt() && x.Num().IsInt64()) || ok && v != x.Num().Int64() {
		t.Errorf("Int64(%s) = %d, %v", a, v, ok)
	}
	exact("Round", a.Round(places, mode), roundRat(x, places, mode))
	if got := a.Round(places, mode).Scale(); got != max(places, 0) {
		t.Errorf("Round(%s, %d) has the scale %d", a, places, got)
	}
	if places >= 0 && !b.IsZero() {
		exact("Quo", a.Quo(b, places, mode), roundRat(new(big.Rat).Quo(x, y), places, mode))
	}
}

// roundRat rounds by the definition: the floor of the absolute value, then the remainder compared with a half.
func roundRat(v *big.Rat, places int, mode Rounding) *big.Rat {
	unit := new(big.Rat).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(max(places, -places))), nil))
	if places < 0 {
		unit.Inv(unit)
	}
	scaled := new(big.Rat).Mul(new(big.Rat).Abs(v), unit)
	floor := new(big.Int).Quo(scaled.Num(), scaled.Denom())
	rest := new(big.Rat).Sub(scaled, new(big.Rat).SetInt(floor))
	half := rest.Cmp(big.NewRat(1, 2))
	if mode != Truncate && (half > 0 || half == 0 && (mode == HalfAway || floor.Bit(0) == 1)) {
		floor.Add(floor, big.NewInt(1))
	}
	out := new(big.Rat).Quo(new(big.Rat).SetInt(floor), unit)
	if v.Sign() < 0 {
		out.Neg(out)
	}
	return out
}
