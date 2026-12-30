package leetcode

import (
	"testing"
)

func TestLC3445Examples(t *testing.T) {
	tests := []struct {
		s    string
		k    int
		want int
	}{
		{
			s:    "12233",
			k:    4,
			want: -1,
		},
		{
			s:    "1122211",
			k:    3,
			want: 1,
		},
		{
			s:    "110",
			k:    3,
			want: -1,
		},
	}
	for i, test := range tests {
		got := maxDifference3445(test.s, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
