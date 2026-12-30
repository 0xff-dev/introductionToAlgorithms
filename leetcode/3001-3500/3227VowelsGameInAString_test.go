package leetcode

import (
	"testing"
)

func TestLC3227Examples(t *testing.T) {
	tests := []struct {
		s    string
		want bool
	}{
		{
			s:    "leetcoder",
			want: true,
		},
		{
			s:    "bbcd",
			want: false,
		},
	}
	for i, test := range tests {
		got := doesAliceWin(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
