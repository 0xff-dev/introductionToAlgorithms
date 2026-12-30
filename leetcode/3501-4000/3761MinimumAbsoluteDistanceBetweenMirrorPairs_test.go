package leetcode

import (
	"testing"
)

func TestLC3761Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{12, 21, 45, 33, 54},
			want: 1,
		},
		{
			nums: []int{120, 21},
			want: 1,
		},
		{
			nums: []int{21, 120},
			want: -1,
		},
	}
	for i, test := range tests {
		got := minMirrorPairDistance(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
