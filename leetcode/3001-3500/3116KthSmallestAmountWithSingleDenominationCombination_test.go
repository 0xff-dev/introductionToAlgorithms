package leetcode

import "testing"

func TestLC3116Examples(t *testing.T) {
	for i, test := range []struct {
		coins []int
		k     int
		want  int64
	}{
		{
			coins: []int{3, 6, 9},
			k:     3,
			want:  9,
		},
		{
			coins: []int{5, 2},
			k:     7,
			want:  12,
		},
	} {
		got := findKthSmallest(test.coins, test.k)
		want := test.want
		if got != want {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
