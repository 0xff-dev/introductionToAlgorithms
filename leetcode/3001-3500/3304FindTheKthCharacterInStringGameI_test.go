package leetcode

import (
	"testing"
)

func TestLC3304Examples(t *testing.T) {
	tests := []struct {
		k    int
		want byte
	}{
		{
			k:    5,
			want: 'b',
		},
		{
			k:    10,
			want: 'c',
		},
	}
	for i, test := range tests {
		got := kthCharacter(test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
