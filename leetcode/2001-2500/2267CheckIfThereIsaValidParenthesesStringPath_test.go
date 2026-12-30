package leetcode

import (
	"testing"
)

func TestLC2267Examples(t *testing.T) {
	tests := []struct {
		grid [][]byte
		want bool
	}{
		{
			grid: [][]byte{{'(', '(', '('}, {')', '(', ')'}, {'(', '(', ')'}, {'(', '(', ')'}},
			want: true,
		},
		{
			grid: [][]byte{{')', ')'}, {'(', '('}},
			want: false,
		},
	}
	for i, test := range tests {
		got := hasValidPath2267(test.grid)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
