package leetcode

import (
	"testing"
)

func TestLC3307Examples(t *testing.T) {
	tests := []struct {
		k          int64
		operations []int
		want       byte
	}{
		{
			k:          5,
			operations: []int{0, 0, 0},
			want:       'a',
		},
		{
			k:          10,
			operations: []int{0, 1, 0, 1},
			want:       'b',
		},
	}
	for i, test := range tests {
		got := kthCharacter3307(test.k, test.operations)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
