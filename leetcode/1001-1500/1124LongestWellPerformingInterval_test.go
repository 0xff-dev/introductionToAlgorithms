package leetcode

import (
	"testing"
)

func TestLC1124Examples(t *testing.T) {
	tests := []struct {
		hours []int
		want  int
	}{
		{
			hours: []int{9, 9, 6, 0, 6, 6, 9},
			want:  3,
		},
		{
			hours: []int{6, 6, 6},
			want:  0,
		},
	}
	for i, test := range tests {
		got := longestWPI(test.hours)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
