package leetcode

import (
	"slices"
	"testing"
)

func TestLC1109Examples(t *testing.T) {
	tests := []struct {
		bookings [][]int
		n        int
		want     []int
	}{
		{
			bookings: [][]int{{1, 2, 10}, {2, 3, 20}, {2, 5, 25}},
			n:        5,
			want:     []int{10, 55, 45, 25, 25},
		},
		{
			bookings: [][]int{{1, 2, 10}, {2, 2, 15}},
			n:        2,
			want:     []int{10, 25},
		},
	}
	for i, test := range tests {
		got := corpFlightBookings(test.bookings, test.n)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
