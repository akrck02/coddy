package viewer

import "testing"

func TestDigitsCountsTheDigitsALineNumberIsWrittenWith(test *testing.T) {
	for _, each := range []struct{ number, digits int }{{1, 1}, {9, 1}, {10, 2}, {99, 2}, {100, 3}, {10000, 5}} {
		if got := digits(each.number); got != each.digits {
			test.Errorf("%d is written with %d digits, want %d", each.number, got, each.digits)
		}
	}
}
