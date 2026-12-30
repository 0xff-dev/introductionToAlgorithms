package leetcode

import (
	"testing"
)

func TestLC3074Examples(t *testing.T) {
	tests := []struct {
		apple    []int
		capacity []int
		want     int
	}{
		{
			apple:    []int{1, 3, 2},
			capacity: []int{4, 3, 1, 5, 2},
			want:     2,
		},
		{
			apple:    []int{5, 5, 5},
			capacity: []int{2, 4, 2, 7},
			want:     4,
		},
	}
	for i, test := range tests {
		got := minimumBoxes(test.apple, test.capacity)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
