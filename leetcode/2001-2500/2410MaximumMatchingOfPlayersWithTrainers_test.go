package leetcode

import "testing"

func TestLC2410Examples(t *testing.T) {
	for i, test := range []struct {
		players  []int
		trainers []int
		want     int
	}{
		{
			players:  []int{4, 7, 9},
			trainers: []int{8, 2, 5, 8},
			want:     2,
		},
		{
			players:  []int{1, 1, 1},
			trainers: []int{10},
			want:     1,
		},
	} {
		got := matchPlayersAndTrainers(test.players, test.trainers)
		want := test.want
		if got != want {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
