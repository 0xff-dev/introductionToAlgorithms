package leetcode

import (
	"testing"
)

func TestLC1184Examples(t *testing.T) {
	tests := []struct {
		distance    []int
		start       int
		destination int
		want        int
	}{
		{
			distance:    []int{1, 2, 3, 4},
			start:       0,
			destination: 1,
			want:        1,
		},
		{
			distance:    []int{1, 2, 3, 4},
			start:       0,
			destination: 2,
			want:        3,
		},
		{
			distance:    []int{1, 2, 3, 4},
			start:       0,
			destination: 3,
			want:        4,
		},
	}
	for i, test := range tests {
		got := distanceBetweenBusStops(test.distance, test.start, test.destination)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
