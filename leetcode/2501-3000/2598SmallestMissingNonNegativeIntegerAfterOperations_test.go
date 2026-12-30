package leetcode

import (
	"testing"
)

func TestLC2598Examples(t *testing.T) {
	tests := []struct {
		nums  []int
		value int
		want  int
	}{
		{
			nums:  []int{1, -10, 7, 13, 6, 8},
			value: 5,
			want:  4,
		},
		{
			nums:  []int{1, -10, 7, 13, 6, 8},
			value: 7,
			want:  2,
		},
	}
	for i, test := range tests {
		got := findSmallestInteger(test.nums, test.value)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
