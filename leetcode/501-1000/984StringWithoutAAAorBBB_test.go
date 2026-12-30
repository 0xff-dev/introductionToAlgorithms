package leetcode

import (
	"strings"
	"testing"
)

func TestStrWithout3a3b(t *testing.T) {
	for _, test := range [][2]int{{1, 2}, {4, 1}, {2, 2}, {0, 2}, {2, 0}} {
		a, b := test[0], test[1]
		got := strWithout3a3b(a, b)
		if len(got) != a+b || strings.Count(got, "a") != a || strings.Count(got, "b") != b ||
			strings.Contains(got, "aaa") || strings.Contains(got, "bbb") {
			t.Errorf("strWithout3a3b(%d, %d) = %q, invalid letter counts or run", a, b, got)
		}
	}
}
