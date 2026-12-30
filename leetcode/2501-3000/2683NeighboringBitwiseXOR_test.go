package leetcode

import (
	"testing"
)

func TestLC2683Examples(t *testing.T) {
	tests := []struct {
		derived []int
		want    bool
	}{
		{
			derived: []int{1, 1, 0},
			want:    true,
		},
		{
			derived: []int{1, 1},
			want:    true,
		},
		{
			derived: []int{1, 0},
			want:    false,
		},
	}
	for i, test := range tests {
		got := doesValidArrayExist(test.derived)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
