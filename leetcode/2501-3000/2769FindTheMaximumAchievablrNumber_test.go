package leetcode

import (
	"testing"
)

func TestLC2769Examples(t *testing.T) {
	tests := []struct {
		num  int
		t    int
		want int
	}{
		{
			num:  4,
			t:    1,
			want: 6,
		},
		{
			num:  3,
			t:    2,
			want: 7,
		},
	}
	for i, test := range tests {
		got := theMaximumAchievableX(test.num, test.t)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
