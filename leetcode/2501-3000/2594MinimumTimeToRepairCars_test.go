package leetcode

import (
	"testing"
)

func TestLC2594Examples(t *testing.T) {
	tests := []struct {
		ranks []int
		cars  int
		want  int64
	}{
		{
			ranks: []int{4, 2, 3, 1},
			cars:  10,
			want:  16,
		},
		{
			ranks: []int{5, 1, 8},
			cars:  6,
			want:  16,
		},
	}
	for i, test := range tests {
		got := repairCars(test.ranks, test.cars)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
