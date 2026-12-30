package leetcode

import (
	"testing"
)

func TestLC1550Examples(t *testing.T) {
	tests := []struct {
		arr  []int
		want bool
	}{
		{
			arr:  []int{2, 6, 4, 1},
			want: false,
		},
		{
			arr:  []int{1, 2, 34, 3, 4, 5, 7, 23, 12},
			want: true,
		},
	}
	for i, test := range tests {
		got := threeConsecutiveOdds(test.arr)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
