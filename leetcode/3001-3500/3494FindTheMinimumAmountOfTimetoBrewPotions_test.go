package leetcode

import (
	"testing"
)

func TestLC3494Examples(t *testing.T) {
	tests := []struct {
		skill []int
		mana  []int
		want  int64
	}{
		{
			skill: []int{1, 5, 2, 4},
			mana:  []int{5, 1, 4, 2},
			want:  110,
		},
		{
			skill: []int{1, 1, 1},
			mana:  []int{1, 1, 1},
			want:  5,
		},
	}
	for i, test := range tests {
		got := minTime3494(test.skill, test.mana)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
