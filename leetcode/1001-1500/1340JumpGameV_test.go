package leetcode

import (
	"testing"
)

func TestLC1340Examples(t *testing.T) {
	tests := []struct {
		arr  []int
		d    int
		want int
	}{
		{
			arr:  []int{6, 4, 14, 6, 8, 13, 9, 7, 10, 6, 12},
			d:    2,
			want: 4,
		},
		{
			arr:  []int{3, 3, 3, 3, 3},
			d:    3,
			want: 1,
		},
		{
			arr:  []int{7, 6, 5, 4, 3, 2, 1},
			d:    1,
			want: 7,
		},
	}
	for i, test := range tests {
		got := maxJumps(test.arr, test.d)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
