package leetcode

import (
	"math"
	"testing"
)

func TestLC1792Examples(t *testing.T) {
	for i, test := range []struct {
		classes       [][]int
		extraStudents int
		want          float64
	}{
		{
			classes:       [][]int{{1, 2}, {3, 5}, {2, 2}},
			extraStudents: 2,
			want:          0.78333,
		},
		{
			classes:       [][]int{{2, 4}, {3, 9}, {4, 5}, {2, 10}},
			extraStudents: 4,
			want:          0.53485,
		},
	} {
		got := maxAverageRatio(test.classes, test.extraStudents)
		want := test.want
		if math.IsNaN(got) || math.Abs(got-want) > 1e-5 {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
