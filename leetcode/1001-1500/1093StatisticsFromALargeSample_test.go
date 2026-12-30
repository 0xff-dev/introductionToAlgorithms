package leetcode

import (
	"math"
	"slices"
	"testing"
)

func TestSampleStats(t *testing.T) {
	for _, test := range []struct {
		count [256]int
		want  []float64
	}{
		{[256]int{1: 1, 2: 1, 4: 2}, []float64{1, 4, 2.75, 3, 4}},
		{[256]int{0: 3, 255: 1}, []float64{0, 255, 63.75, 0, 0}},
		{[256]int{3: 1, 7: 3, 9: 1}, []float64{3, 9, 6.6, 7, 7}},
	} {
		got := sampleStats(test.count[:])
		if !slices.EqualFunc(got, test.want, func(a, b float64) bool { return math.Abs(a-b) <= 1e-5 }) {
			t.Errorf("sampleStats = %v, want %v", got, test.want)
		}
	}
}
