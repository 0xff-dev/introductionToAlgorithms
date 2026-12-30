package leetcode

import (
	"testing"
)

func TestLC3337Examples(t *testing.T) {
	tests := []struct {
		s    string
		t    int
		nums []int
		want int
	}{
		{
			s:    "abcyy",
			t:    2,
			nums: []int{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 2},
			want: 7,
		},
		{
			s:    "azbk",
			t:    1,
			nums: []int{2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2},
			want: 8,
		},
	}
	for i, test := range tests {
		got := lengthAfterTransformations3337(test.s, test.t, test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
