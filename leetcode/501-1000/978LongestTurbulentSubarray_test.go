package leetcode

import (
	"testing"
)

func TestLC978Examples(t *testing.T) {
	tests := []struct {
		arr  []int
		want int
	}{
		{
			arr:  []int{9, 4, 2, 10, 7, 8, 8, 1, 9},
			want: 5,
		},
		{
			arr:  []int{4, 8, 12, 16},
			want: 2,
		},
		{
			arr:  []int{100},
			want: 1,
		},
	}
	for i, test := range tests {
		got := maxTurbulenceSize(test.arr)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
