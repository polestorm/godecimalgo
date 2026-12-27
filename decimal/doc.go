// Package decimal holds exact decimal numbers: amounts of money, quantities, rates.
//
// A [Decimal] is a whole coefficient and a scale, the number of digits after the point: 19.90 is 1990 with the
// scale 2. Addition, subtraction, multiplication and comparison are exact and have no limit of digits. Only
// [Decimal.Quo] and [Decimal.Round] lose digits, and both are told how many places to keep and how to round.
//
// The scale is kept as written: 1.50 is written back as "1.50". [Decimal.Normalize] drops the trailing zeros.
// Two numbers of the same value and different scales are equal under [Decimal.Equal] and [Decimal.Cmp]. The
// operator == does not compile on this type, and a Decimal cannot be the key of a map; its String can.
//
// Values are immutable and safe for concurrent use. The zero value is 0.
//
// The package sets no limit on the length of a number. A program that computes on untrusted input checks the
// length of the text before [Parse] and [Decimal.Precision] of the results, and the number of places it passes to
// [Decimal.Quo] and [Decimal.Round].
package decimal
