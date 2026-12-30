package leetcode

import (
	"testing"
)

func TestLC1187Examples(t *testing.T) {
	tests := []struct {
		arr1 []int
		arr2 []int
		want int
	}{
		{
			arr1: []int{1, 5, 3, 6, 7},
			arr2: []int{1, 3, 2, 4},
			want: 1,
		},
		{
			arr1: []int{1, 5, 3, 6, 7},
			arr2: []int{4, 3, 1},
			want: 2,
		},
		{
			arr1: []int{1, 5, 3, 6, 7},
			arr2: []int{1, 6, 3, 3},
			want: -1,
		},
	}
	for i, test := range tests {
		got := makeArrayIncreasing(test.arr1, test.arr2)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
