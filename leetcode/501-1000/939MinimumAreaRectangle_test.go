package leetcode

import "testing"

func TestLC939Examples(t *testing.T) {
	for i, test := range []struct {
		points [][]int
		want   int
	}{
		{
			points: [][]int{{1, 1}, {1, 3}, {3, 1}, {3, 3}, {2, 2}},
			want:   4,
		},
		{
			points: [][]int{{1, 1}, {1, 3}, {3, 1}, {3, 3}, {4, 1}, {4, 3}},
			want:   2,
		},
	} {
		got := minAreaRect(test.points)
		want := test.want
		if got != want {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
