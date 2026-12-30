package leetcode

import (
	"math"
	"testing"
)

func TestLC1344Examples(t *testing.T) {
	tests := []struct {
		hour    int
		minutes int
		want    float64
	}{
		{
			hour:    12,
			minutes: 30,
			want:    165.0,
		},
		{
			hour:    3,
			minutes: 30,
			want:    75.0,
		},
		{
			hour:    3,
			minutes: 15,
			want:    7.5,
		},
	}
	for i, test := range tests {
		got := angleClock(test.hour, test.minutes)
		if math.Abs(got-test.want) > 1e-6*max(1, math.Abs(test.want)) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
