package leetcode

import (
	"slices"
	"testing"
)

func TestLC821Examples(t *testing.T) {
	tests := []struct {
		s    string
		c    byte
		want []int
	}{
		{
			s:    "loveleetcode",
			c:    'e',
			want: []int{3, 2, 1, 0, 1, 0, 0, 1, 2, 2, 1, 0},
		},
		{
			s:    "aaab",
			c:    'b',
			want: []int{3, 2, 1, 0},
		},
	}
	for i, test := range tests {
		got := shortestToChar(test.s, test.c)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
