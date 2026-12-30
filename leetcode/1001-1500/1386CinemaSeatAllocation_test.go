package leetcode

import (
	"testing"
)

func TestLC1386Examples(t *testing.T) {
	tests := []struct {
		n             int
		reservedSeats [][]int
		want          int
	}{
		{
			n:             3,
			reservedSeats: [][]int{{1, 2}, {1, 3}, {1, 8}, {2, 6}, {3, 1}, {3, 10}},
			want:          4,
		},
		{
			n:             2,
			reservedSeats: [][]int{{2, 1}, {1, 8}, {2, 6}},
			want:          2,
		},
		{
			n:             4,
			reservedSeats: [][]int{{4, 3}, {1, 4}, {4, 6}, {1, 7}},
			want:          4,
		},
	}
	for i, test := range tests {
		got := maxNumberOfFamilies(test.n, test.reservedSeats)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
