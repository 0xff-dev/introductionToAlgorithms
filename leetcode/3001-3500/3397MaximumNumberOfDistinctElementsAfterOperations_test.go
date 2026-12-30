package leetcode

import (
	"testing"
)

func TestLC3397Examples(t *testing.T) {
	tests := []struct {
		nums []int
		k    int
		want int
	}{
		{
			nums: []int{1, 2, 2, 3, 3, 4},
			k:    2,
			want: 6,
		},
		{
			nums: []int{4, 4, 4, 4},
			k:    1,
			want: 3,
		},
	}
	for i, test := range tests {
		got := maxDistinctElements(test.nums, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
