package graph

import "testing"

func TestCountOilDeposits(t *testing.T) {
	for _, test := range []struct {
		grid []string
		want int
	}{
		{nil, 0},
		{[]string{"...", "..."}, 0},
		{[]string{"@..@", ".@..", "..@."}, 2},
		{[]string{"@@", "", "..@"}, 2},
	} {
		if got := CountOilDeposits(test.grid); got != test.want {
			t.Errorf("CountOilDeposits(%q) = %d, want %d", test.grid, got, test.want)
		}
	}
}
