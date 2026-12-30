package leetcode

import (
	"slices"
	"testing"
)

func TestLC1769Examples(t *testing.T) {
	tests := []struct {
		boxes string
		want  []int
	}{
		{
			boxes: "110",
			want:  []int{1, 1, 3},
		},
		{
			boxes: "001011",
			want:  []int{11, 8, 5, 4, 3, 4},
		},
	}
	for i, test := range tests {
		got := minOperations1769(test.boxes)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
