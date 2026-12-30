package leetcode

import (
	"math"
	"testing"
)

func TestLC3453Examples(t *testing.T) {
	for i, test := range []struct {
		squares [][]int
		want    float64
	}{
		{
			squares: [][]int{{0, 0, 1}, {2, 2, 1}},
			want:    1.0,
		},
		{
			squares: [][]int{{0, 0, 2}, {1, 1, 1}},
			want:    1.16667,
		},
	} {
		got := separateSquares3453(test.squares)
		want := test.want
		if math.IsNaN(got) || math.Abs(got-want) > 1e-5 {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
