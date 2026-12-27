package decimal_test

import (
	"fmt"

	"github.com/polestorm/godecimalgo/decimal"
)

func Example() {
	price := decimal.MustParse("19.90")
	net := price.Mul(decimal.New(3, 0))
	tax := net.Mul(decimal.MustParse("0.23")).Round(2, decimal.HalfAway)
	fmt.Println(net, tax, net.Add(tax))
	// Output: 59.70 13.73 73.43
}

func ExampleDecimal_Quo() {
	d := decimal.New(10, 0)
	fmt.Println(d.Quo(decimal.New(4, 0), 0, decimal.HalfAway))
	fmt.Println(d.Quo(decimal.New(4, 0), 0, decimal.HalfEven))
	fmt.Println(d.Quo(decimal.New(3, 0), 4, decimal.Truncate))
	// Output:
	// 3
	// 2
	// 3.3333
}

func ExampleDecimal_Normalize() {
	d := decimal.MustParse("1.50")
	fmt.Println(d, d.Normalize(), d.Equal(d.Normalize()))
	// Output: 1.50 1.5 true
}
