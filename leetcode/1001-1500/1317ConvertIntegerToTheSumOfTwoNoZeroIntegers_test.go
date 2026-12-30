package leetcode

import (
	"strconv"
	"strings"
	"testing"
)

func TestLC1317Examples(t *testing.T) {
	for _, n := range []int{2, 11, 100, 10_000} {
		got := getNoZeroIntegers(n)
		if len(got) != 2 || got[0] <= 0 || got[1] <= 0 || got[0]+got[1] != n ||
			strings.ContainsRune(strconv.Itoa(got[0]), '0') || strings.ContainsRune(strconv.Itoa(got[1]), '0') {
			t.Fatalf("getNoZeroIntegers(%d) = %v, want two positive integers without zero digits summing to %d", n, got, n)
		}
	}
}
