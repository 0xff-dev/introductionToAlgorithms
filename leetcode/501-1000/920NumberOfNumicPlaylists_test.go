package leetcode

import (
	"testing"
)

func TestLC920Examples(t *testing.T) {
	tests := []struct {
		n    int
		goal int
		k    int
		want int
	}{
		{
			n:    3,
			goal: 3,
			k:    1,
			want: 6,
		},
		{
			n:    2,
			goal: 3,
			k:    0,
			want: 6,
		},
		{
			n:    2,
			goal: 3,
			k:    1,
			want: 2,
		},
	}
	for i, test := range tests {
		got := numMusicPlaylists(test.n, test.goal, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
