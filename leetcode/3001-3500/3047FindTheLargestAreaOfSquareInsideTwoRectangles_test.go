package leetcode

import "testing"

func TestLC3047Examples(t *testing.T) {
	for i, test := range []struct {
		bottomLeft [][]int
		topRight   [][]int
		want       int64
	}{
		{
			bottomLeft: [][]int{{1, 1}, {2, 2}, {3, 1}},
			topRight:   [][]int{{3, 3}, {4, 4}, {6, 6}},
			want:       1,
		},
		{
			bottomLeft: [][]int{{1, 1}, {1, 3}, {1, 5}},
			topRight:   [][]int{{5, 5}, {5, 7}, {5, 9}},
			want:       4,
		},
		{
			bottomLeft: [][]int{{1, 1}, {2, 2}, {1, 2}},
			topRight:   [][]int{{3, 3}, {4, 4}, {3, 4}},
			want:       1,
		},
	} {
		got := largestSquareArea(test.bottomLeft, test.topRight)
		want := test.want
		if got != want {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
