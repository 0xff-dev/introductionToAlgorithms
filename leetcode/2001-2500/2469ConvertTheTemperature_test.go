package leetcode

import (
	"math"
	"slices"
	"testing"
)

func TestLC2469Examples(t *testing.T) {
	tests := []struct {
		celsius float64
		want    []float64
	}{
		{
			celsius: 36.5,
			want:    []float64{309.65, 97.7},
		},
		{
			celsius: 122.11,
			want:    []float64{395.26, 251.798},
		},
	}
	for i, test := range tests {
		got := convertTemperature(test.celsius)
		if !slices.EqualFunc(got, test.want, func(a, b float64) bool { return math.Abs(a-b) <= 1e-6*max(1, math.Abs(b)) }) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
