package leetcode

import (
	"testing"
)

func TestLC941Examples(t *testing.T) {
	tests := []struct {
		arr  []int
		want bool
	}{
		{
			arr:  []int{2, 1},
			want: false,
		},
		{
			arr:  []int{3, 5, 5},
			want: false,
		},
		{
			arr:  []int{0, 3, 2, 1},
			want: true,
		},
	}
	for i, test := range tests {
		got := validMountainArray(test.arr)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
