package leetcode

import (
	"testing"
)

func TestLC1835Examples(t *testing.T) {
	tests := []struct {
		arr1 []int
		arr2 []int
		want int
	}{
		{
			arr1: []int{1, 2, 3},
			arr2: []int{6, 5},
			want: 0,
		},
		{
			arr1: []int{12},
			arr2: []int{4},
			want: 4,
		},
	}
	for i, test := range tests {
		got := getXORSum(test.arr1, test.arr2)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
