package leetcode

import (
	"testing"
)

func TestLC3041Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{2, 1, 5, 1, 1},
			want: 3,
		},
		{
			nums: []int{1, 4, 7, 10},
			want: 1,
		},
	}
	for i, test := range tests {
		got := maxSelectedElements(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
