package leetcode

import (
	"testing"
)

func TestLC2528Examples(t *testing.T) {
	tests := []struct {
		stations []int
		r        int
		k        int
		want     int64
	}{
		{
			stations: []int{1, 2, 4, 5, 0},
			r:        1,
			k:        2,
			want:     5,
		},
		{
			stations: []int{4, 4, 4, 4},
			r:        0,
			k:        3,
			want:     4,
		},
	}
	for i, test := range tests {
		got := maxPower2528(test.stations, test.r, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
