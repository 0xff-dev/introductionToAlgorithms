package leetcode

import (
	"testing"
)

func TestLC540Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{1, 1, 2, 3, 3, 4, 4, 8, 8},
			want: 2,
		},
		{
			nums: []int{3, 3, 7, 7, 10, 11, 11},
			want: 10,
		},
	}
	for i, test := range tests {
		got := singleNonDuplicate(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
