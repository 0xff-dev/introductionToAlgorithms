package leetcode

import (
	"slices"
	"testing"
)

func TestLC2121Examples(t *testing.T) {
	tests := []struct {
		arr  []int
		want []int64
	}{
		{
			arr:  []int{2, 1, 3, 1, 2, 3, 3},
			want: []int64{4, 2, 7, 2, 4, 4, 5},
		},
		{
			arr:  []int{10, 5, 10, 10},
			want: []int64{5, 0, 3, 4},
		},
	}
	for i, test := range tests {
		got := getDistances2121(test.arr)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
