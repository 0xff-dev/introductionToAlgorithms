package leetcode

import (
	"testing"
)

func TestLC2895Examples(t *testing.T) {
	tests := []struct {
		processorTime []int
		tasks         []int
		want          int
	}{
		{
			processorTime: []int{8, 10},
			tasks:         []int{2, 2, 3, 1, 8, 7, 4, 5},
			want:          16,
		},
		{
			processorTime: []int{10, 20},
			tasks:         []int{2, 3, 1, 2, 5, 8, 4, 3},
			want:          23,
		},
	}
	for i, test := range tests {
		got := minProcessingTime(test.processorTime, test.tasks)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
