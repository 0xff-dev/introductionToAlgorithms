package leetcode

import "testing"

func TestLC2463Examples(t *testing.T) {
	for i, test := range []struct {
		robot   []int
		factory [][]int
		want    int64
	}{
		{
			robot:   []int{0, 4, 6},
			factory: [][]int{{2, 2}, {6, 2}},
			want:    4,
		},
		{
			robot:   []int{1, -1},
			factory: [][]int{{-2, 1}, {2, 1}},
			want:    2,
		},
	} {
		got := minimumTotalDistance(test.robot, test.factory)
		want := test.want
		if got != want {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
