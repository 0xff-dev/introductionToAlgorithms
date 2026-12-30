package leetcode

import (
	"slices"
	"testing"
)

func TestLC2007Examples(t *testing.T) {
	tests := []struct {
		changed []int
		want    []int
	}{
		{
			changed: []int{1, 3, 4, 2, 6, 8},
			want:    []int{1, 3, 4},
		},
		{
			changed: []int{6, 3, 0, 1},
			want:    []int{},
		},
		{
			changed: []int{1},
			want:    []int{},
		},
	}
	for i, test := range tests {
		got := findOriginalArray(test.changed)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
