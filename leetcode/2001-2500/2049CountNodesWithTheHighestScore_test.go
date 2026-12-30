package leetcode

import (
	"testing"
)

func TestLC2049Examples(t *testing.T) {
	tests := []struct {
		parents []int
		want    int
	}{
		{
			parents: []int{-1, 2, 0, 2, 0},
			want:    3,
		},
		{
			parents: []int{-1, 2, 0},
			want:    2,
		},
	}
	for i, test := range tests {
		got := countHighestScoreNodes(test.parents)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
