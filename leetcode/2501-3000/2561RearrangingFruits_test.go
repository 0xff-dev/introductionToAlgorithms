package leetcode

import "testing"

func TestLC2561Examples(t *testing.T) {
	for i, test := range []struct {
		basket1 []int
		basket2 []int
		want    int64
	}{
		{
			basket1: []int{4, 2, 2, 2},
			basket2: []int{1, 4, 1, 2},
			want:    1,
		},
		{
			basket1: []int{2, 3, 4, 1},
			basket2: []int{3, 2, 5, 1},
			want:    -1,
		},
	} {
		got := minCost2561(test.basket1, test.basket2)
		want := test.want
		if got != want {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
