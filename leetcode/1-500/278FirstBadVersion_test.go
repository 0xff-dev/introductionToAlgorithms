package leetcode

import "testing"

func TestFirstBadVersion(t *testing.T) {
	for _, test := range []struct{ total, firstBad int }{{1, 1}, {10, 1}, {10, 7}, {10, 10}} {
		got := firstBadVersion(test.total, func(version int) bool { return version >= test.firstBad })
		if got != test.firstBad {
			t.Errorf("firstBadVersion(%d) = %d, want %d", test.total, got, test.firstBad)
		}
	}
}
