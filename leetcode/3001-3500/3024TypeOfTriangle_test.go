package leetcode

import (
	"testing"
)

func TestLC3024Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want string
	}{
		{
			nums: []int{3, 3, 3},
			want: "equilateral",
		},
		{
			nums: []int{3, 4, 5},
			want: "scalene",
		},
	}
	for i, test := range tests {
		got := triangleType(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
