package leetcode

import (
	"testing"
)

func TestLC845Examples(t *testing.T) {
	tests := []struct {
		arr  []int
		want int
	}{
		{
			arr:  []int{2, 1, 4, 7, 3, 2, 5},
			want: 5,
		},
		{
			arr:  []int{2, 2, 2},
			want: 0,
		},
	}
	for i, test := range tests {
		got := longestMountain(test.arr)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
