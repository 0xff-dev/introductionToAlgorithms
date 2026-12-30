package leetcode

import (
	"testing"
)

func TestLC914Examples(t *testing.T) {
	tests := []struct {
		deck []int
		want bool
	}{
		{
			deck: []int{1, 2, 3, 4, 4, 3, 2, 1},
			want: true,
		},
		{
			deck: []int{1, 1, 1, 2, 2, 2, 3, 3},
			want: false,
		},
	}
	for i, test := range tests {
		got := hasGroupsSizeX(test.deck)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
