package leetcode

import (
	"slices"
	"testing"
)

func TestLC1860Examples(t *testing.T) {
	tests := []struct {
		memory1 int
		memory2 int
		want    []int
	}{
		{
			memory1: 2,
			memory2: 2,
			want:    []int{3, 1, 0},
		},
		{
			memory1: 8,
			memory2: 11,
			want:    []int{6, 0, 4},
		},
	}
	for i, test := range tests {
		got := memLeak(test.memory1, test.memory2)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
