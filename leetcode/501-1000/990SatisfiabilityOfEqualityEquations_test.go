package leetcode

import (
	"testing"
)

func TestLC990Examples(t *testing.T) {
	tests := []struct {
		equations []string
		want      bool
	}{
		{
			equations: []string{"a==b", "b!=a"},
			want:      false,
		},
		{
			equations: []string{"b==a", "a==b"},
			want:      true,
		},
	}
	for i, test := range tests {
		got := equationsPossible(test.equations)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
