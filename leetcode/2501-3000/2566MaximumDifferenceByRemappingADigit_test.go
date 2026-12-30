package leetcode

import (
	"testing"
)

func TestLC2566Examples(t *testing.T) {
	tests := []struct {
		num  int
		want int
	}{
		{
			num:  11891,
			want: 99009,
		},
		{
			num:  90,
			want: 99,
		},
	}
	for i, test := range tests {
		got := minMaxDifference(test.num)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
