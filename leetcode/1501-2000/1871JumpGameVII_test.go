package leetcode

import (
	"testing"
)

func TestLC1871Examples(t *testing.T) {
	tests := []struct {
		s       string
		minJump int
		maxJump int
		want    bool
	}{
		{
			s:       "011010",
			minJump: 2,
			maxJump: 3,
			want:    true,
		},
		{
			s:       "01101110",
			minJump: 2,
			maxJump: 3,
			want:    false,
		},
	}
	for i, test := range tests {
		got := canReach1871(test.s, test.minJump, test.maxJump)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
