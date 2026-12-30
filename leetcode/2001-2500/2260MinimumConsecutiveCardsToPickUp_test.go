package leetcode

import (
	"testing"
)

func TestLC2260Examples(t *testing.T) {
	tests := []struct {
		cards []int
		want  int
	}{
		{
			cards: []int{3, 4, 2, 3, 4, 7},
			want:  4,
		},
		{
			cards: []int{1, 0, 5, 3},
			want:  -1,
		},
	}
	for i, test := range tests {
		got := minimumCardPickup(test.cards)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
