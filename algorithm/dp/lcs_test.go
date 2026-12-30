package dp

import "testing"

func TestLCSLength(t *testing.T) {
	for _, impl := range []struct {
		name  string
		solve func(string, string) int
	}{
		{"table", LCSLength},
		{"rolling", LCSLengthRolling},
	} {
		t.Run(impl.name, func(t *testing.T) {
			for _, test := range []struct {
				a, b string
				want int
			}{
				{"ab", "ab", 2},
				{"ABCBDAB", "BDCABA", 4},
				{"aa", "aaaa", 2},
				{"", "abc", 0},
				{"xyz", "abc", 0},
			} {
				if got := impl.solve(test.a, test.b); got != test.want {
					t.Errorf("LCS length of %q and %q = %d, want %d", test.a, test.b, got, test.want)
				}
			}
		})
	}
}
