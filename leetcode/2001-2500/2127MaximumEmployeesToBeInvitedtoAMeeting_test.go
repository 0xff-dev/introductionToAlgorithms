package leetcode

import (
	"testing"
)

func TestLC2127Examples(t *testing.T) {
	tests := []struct {
		favorite []int
		want     int
	}{
		{
			favorite: []int{2, 2, 1, 2},
			want:     3,
		},
		{
			favorite: []int{1, 2, 0},
			want:     3,
		},
		{
			favorite: []int{3, 0, 1, 4, 1},
			want:     4,
		},
	}
	for i, test := range tests {
		got := maximumInvitations(test.favorite)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
