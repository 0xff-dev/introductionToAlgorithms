package leetcode

import (
	"testing"
)

func TestLC954Examples(t *testing.T) {
	tests := []struct {
		arr  []int
		want bool
	}{
		{
			arr:  []int{3, 1, 3, 6},
			want: false,
		},
		{
			arr:  []int{2, 1, 2, 6},
			want: false,
		},
		{
			arr:  []int{4, -2, 2, -4},
			want: true,
		},
	}
	for i, test := range tests {
		got := canReorderDoubled(test.arr)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
