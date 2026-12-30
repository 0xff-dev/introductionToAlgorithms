package leetcode

import (
	"slices"
	"testing"
)

func TestLC1089Examples(t *testing.T) {
	for i, test := range []struct {
		arr  []int
		want []int
	}{
		{
			arr:  []int{1, 0, 2, 3, 0, 4, 5, 0},
			want: []int{1, 0, 0, 2, 3, 0, 0, 4},
		},
		{
			arr:  []int{1, 2, 3},
			want: []int{1, 2, 3},
		},
	} {
		duplicateZeros(test.arr)
		got := test.arr
		want := test.want
		if !slices.Equal(got, want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
