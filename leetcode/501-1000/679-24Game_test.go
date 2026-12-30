package leetcode

import (
	"testing"
)

func TestLC679Examples(t *testing.T) {
	tests := []struct {
		cards []int
		want  bool
	}{
		{
			cards: []int{4, 1, 8, 7},
			want:  true,
		},
		{
			cards: []int{1, 2, 1, 2},
			want:  false,
		},
	}
	for i, test := range tests {
		got := judgePoint24(test.cards)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
