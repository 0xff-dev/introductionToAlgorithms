package leetcode

import (
	"testing"
)

func TestLC1375Examples(t *testing.T) {
	tests := []struct {
		flips []int
		want  int
	}{
		{
			flips: []int{3, 2, 4, 1, 5},
			want:  2,
		},
		{
			flips: []int{4, 1, 2, 3},
			want:  1,
		},
	}
	for i, test := range tests {
		got := numTimesAllBlue(test.flips)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
