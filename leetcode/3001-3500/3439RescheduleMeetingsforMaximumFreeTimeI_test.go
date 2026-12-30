package leetcode

import (
	"testing"
)

func TestLC3439Examples(t *testing.T) {
	tests := []struct {
		eventTime int
		k         int
		startTime []int
		endTime   []int
		want      int
	}{
		{
			eventTime: 5,
			k:         1,
			startTime: []int{1, 3},
			endTime:   []int{2, 5},
			want:      2,
		},
		{
			eventTime: 10,
			k:         1,
			startTime: []int{0, 2, 9},
			endTime:   []int{1, 4, 10},
			want:      6,
		},
		{
			eventTime: 5,
			k:         2,
			startTime: []int{0, 1, 2, 3, 4},
			endTime:   []int{1, 2, 3, 4, 5},
			want:      0,
		},
	}
	for i, test := range tests {
		got := maxFreeTime(test.eventTime, test.k, test.startTime, test.endTime)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
