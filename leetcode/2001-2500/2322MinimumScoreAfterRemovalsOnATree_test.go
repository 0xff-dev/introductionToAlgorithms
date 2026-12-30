package leetcode

import "testing"

func TestLC2322Examples(t *testing.T) {
	for i, test := range []struct {
		nums  []int
		edges [][]int
		want  int
	}{
		{
			nums:  []int{1, 5, 5, 4, 11},
			edges: [][]int{{0, 1}, {1, 2}, {1, 3}, {3, 4}},
			want:  9,
		},
		{
			nums:  []int{5, 5, 2, 4, 4, 2},
			edges: [][]int{{0, 1}, {1, 2}, {5, 2}, {4, 3}, {1, 3}},
			want:  0,
		},
	} {
		got := minimumScore(test.nums, test.edges)
		want := test.want
		if got != want {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
