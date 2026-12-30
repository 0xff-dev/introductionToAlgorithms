package leetcode

import (
	"testing"
)

func TestLC2573Examples(t *testing.T) {
	tests := []struct {
		lcp  [][]int
		want string
	}{
		{
			lcp:  [][]int{{4, 0, 2, 0}, {0, 3, 0, 1}, {2, 0, 2, 0}, {0, 1, 0, 1}},
			want: "abab",
		},
		{
			lcp:  [][]int{{4, 3, 2, 1}, {3, 3, 2, 1}, {2, 2, 2, 1}, {1, 1, 1, 1}},
			want: "aaaa",
		},
		{
			lcp:  [][]int{{4, 3, 2, 1}, {3, 3, 2, 1}, {2, 2, 2, 1}, {1, 1, 1, 3}},
			want: "",
		},
	}
	for i, test := range tests {
		got := findTheString(test.lcp)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
