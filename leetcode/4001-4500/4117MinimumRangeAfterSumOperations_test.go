package leetcode

import "testing"

func TestMinRange(t *testing.T) {
	for _, test := range []struct{ a, b, c, want int }{
		{9, 2, 5, 5},
		{5, 7, 6, 2},
		{3, 3, 3, 0},
		{1, 1, 2, 1},
	} {
		if got := minRange(test.a, test.b, test.c); got != test.want {
			t.Errorf("minRange(%d, %d, %d) = %d, want %d", test.a, test.b, test.c, got, test.want)
		}
	}
}
