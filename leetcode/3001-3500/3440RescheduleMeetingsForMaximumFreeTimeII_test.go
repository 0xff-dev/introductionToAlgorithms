package leetcode

import (
	"testing"
)

func TestLC3440Examples(t *testing.T) {
	tests := []struct {
		eventTime int
		startTime []int
		endTime   []int
		want      int
	}{
		{
			eventTime: 5,
			startTime: []int{1, 3},
			endTime:   []int{2, 5},
			want:      2,
		},
		{
			eventTime: 10,
			startTime: []int{0, 7, 9},
			endTime:   []int{1, 8, 10},
			want:      7,
		},
	}
	for i, test := range tests {
		got := maxFreeTime3440(test.eventTime, test.startTime, test.endTime)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
