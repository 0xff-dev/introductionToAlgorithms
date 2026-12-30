package leetcode

import (
	"math"
	"testing"
)

func TestLC857Examples(t *testing.T) {
	tests := []struct {
		quality []int
		wage    []int
		k       int
		want    float64
	}{
		{
			quality: []int{10, 20, 5},
			wage:    []int{70, 50, 30},
			k:       2,
			want:    105.0,
		},
		{
			quality: []int{3, 1, 10, 10, 1},
			wage:    []int{4, 8, 2, 2, 7},
			k:       3,
			want:    30.66667,
		},
	}
	for i, test := range tests {
		got := mincostToHireWorkers(test.quality, test.wage, test.k)
		if math.Abs(got-test.want) > 1e-6*max(1, math.Abs(test.want)) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
