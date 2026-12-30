package leetcode

import (
	"testing"
)

func TestLC3296Examples(t *testing.T) {
	tests := []struct {
		mountainHeight int
		workerTimes    []int
		want           int64
	}{
		{
			mountainHeight: 4,
			workerTimes:    []int{2, 1, 1},
			want:           3,
		},
		{
			mountainHeight: 10,
			workerTimes:    []int{3, 2, 2, 4},
			want:           12,
		},
		{
			mountainHeight: 5,
			workerTimes:    []int{1},
			want:           15,
		},
	}
	for i, test := range tests {
		got := minNumberOfSeconds(test.mountainHeight, test.workerTimes)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
