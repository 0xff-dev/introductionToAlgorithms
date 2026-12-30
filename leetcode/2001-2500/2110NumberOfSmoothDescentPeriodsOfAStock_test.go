package leetcode

import (
	"testing"
)

func TestLC2110Examples(t *testing.T) {
	tests := []struct {
		prices []int
		want   int64
	}{
		{
			prices: []int{3, 2, 1, 4},
			want:   7,
		},
		{
			prices: []int{8, 6, 7, 7},
			want:   4,
		},
		{
			prices: []int{1},
			want:   1,
		},
	}
	for i, test := range tests {
		got := getDescentPeriods(test.prices)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
