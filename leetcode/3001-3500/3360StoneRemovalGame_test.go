package leetcode

import (
	"testing"
)

func TestLC3360Examples(t *testing.T) {
	tests := []struct {
		n    int
		want bool
	}{
		{
			n:    12,
			want: true,
		},
		{
			n:    1,
			want: false,
		},
	}
	for i, test := range tests {
		got := canAliceWin(test.n)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
