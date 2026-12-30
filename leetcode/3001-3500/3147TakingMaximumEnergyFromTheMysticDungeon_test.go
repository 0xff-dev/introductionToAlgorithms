package leetcode

import "testing"

func TestLC3147Examples(t *testing.T) {
	for i, test := range []struct {
		energy []int
		k      int
		want   int
	}{
		{
			energy: []int{5, 2, -10, -5, 1},
			k:      3,
			want:   3,
		},
		{
			energy: []int{-2, -3, -1},
			k:      2,
			want:   -1,
		},
	} {
		got := maximumEnergy(test.energy, test.k)
		want := test.want
		if got != want {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
