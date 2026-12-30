package leetcode

import (
	"testing"
)

func TestLC1432Examples(t *testing.T) {
	tests := []struct {
		num  int
		want int
	}{
		{
			num:  555,
			want: 888,
		},
		{
			num:  9,
			want: 8,
		},
	}
	for i, test := range tests {
		got := maxDiff(test.num)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
