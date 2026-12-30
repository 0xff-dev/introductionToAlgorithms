package leetcode

import (
	"testing"
)

func TestLC3101Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int64
	}{
		{
			nums: []int{0, 1, 1, 1},
			want: 5,
		},
		{
			nums: []int{1, 0, 1, 0},
			want: 10,
		},
	}
	for i, test := range tests {
		got := countAlternatingSubarrays(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
