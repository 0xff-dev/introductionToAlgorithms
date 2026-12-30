package leetcode

import (
	"testing"
)

func TestLC1559Examples(t *testing.T) {
	tests := []struct {
		grid [][]byte
		want bool
	}{
		{
			grid: [][]byte{{'a', 'a', 'a', 'a'}, {'a', 'b', 'b', 'a'}, {'a', 'b', 'b', 'a'}, {'a', 'a', 'a', 'a'}},
			want: true,
		},
		{
			grid: [][]byte{{'c', 'c', 'c', 'a'}, {'c', 'd', 'c', 'c'}, {'c', 'c', 'e', 'c'}, {'f', 'c', 'c', 'c'}},
			want: true,
		},
		{
			grid: [][]byte{{'a', 'b', 'b'}, {'b', 'z', 'b'}, {'b', 'b', 'a'}},
			want: false,
		},
	}
	for i, test := range tests {
		got := containsCycle(test.grid)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
