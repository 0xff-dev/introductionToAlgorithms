package leetcode

import (
	"slices"
	"testing"
)

func TestLC1362Examples(t *testing.T) {
	tests := []struct {
		num  int
		want []int
	}{
		{
			num:  8,
			want: []int{3, 3},
		},
		{
			num:  123,
			want: []int{5, 25},
		},
		{
			num:  999,
			want: []int{40, 25},
		},
	}
	for i, test := range tests {
		got := closestDivisors(test.num)
		slices.Sort(got)
		slices.Sort(test.want)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
