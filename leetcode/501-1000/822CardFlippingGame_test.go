package leetcode

import (
	"testing"
)

func TestLC822Examples(t *testing.T) {
	tests := []struct {
		fronts []int
		backs  []int
		want   int
	}{
		{
			fronts: []int{1, 2, 4, 4, 7},
			backs:  []int{1, 3, 4, 1, 3},
			want:   2,
		},
		{
			fronts: []int{1},
			backs:  []int{1},
			want:   0,
		},
	}
	for i, test := range tests {
		got := flipgame(test.fronts, test.backs)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
