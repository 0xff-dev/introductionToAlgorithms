package leetcode

import (
	"testing"
)

func TestLC2491Examples(t *testing.T) {
	tests := []struct {
		skill []int
		want  int64
	}{
		{
			skill: []int{3, 2, 5, 1, 3, 4},
			want:  22,
		},
		{
			skill: []int{3, 4},
			want:  12,
		},
		{
			skill: []int{1, 1, 2, 3},
			want:  -1,
		},
	}
	for i, test := range tests {
		got := dividePlayers(test.skill)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
