package leetcode

import (
	"slices"
	"testing"
)

func TestLC2177Examples(t *testing.T) {
	tests := []struct {
		num  int64
		want []int64
	}{
		{
			num:  33,
			want: []int64{10, 11, 12},
		},
		{
			num:  4,
			want: []int64{},
		},
	}
	for i, test := range tests {
		got := sumOfThree(test.num)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
