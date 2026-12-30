package dp

import "testing"

func TestMatrixChainCost(t *testing.T) {
	for _, test := range []struct {
		dimensions []int
		want       int
	}{
		{nil, 0},
		{[]int{2, 3}, 0},
		{[]int{2, 3, 4}, 24},
		{[]int{100, 100, 100}, 1_000_000},
		{[]int{30, 35, 15, 5, 10, 20, 25}, 15_125},
	} {
		if got := MatrixChainCost(test.dimensions); got != test.want {
			t.Errorf("MatrixChainCost(%v) = %d, want %d", test.dimensions, got, test.want)
		}
	}
}
