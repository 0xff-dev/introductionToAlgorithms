package leetcode

import (
	"math"
	"testing"
)

func TestLC643Examples(t *testing.T) {
	for i, test := range []struct {
		nums []int
		k    int
		want float64
	}{
		{
			nums: []int{1, 12, -5, -6, 50, 3},
			k:    4,
			want: 12.75,
		},
		{
			nums: []int{5},
			k:    1,
			want: 5.0,
		},
	} {
		got := findMaxAverage(test.nums, test.k)
		want := test.want
		if math.IsNaN(got) || math.Abs(got-want) > 1e-5 {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
