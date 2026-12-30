package leetcode

import (
	"testing"
)

func TestLC3499Examples(t *testing.T) {
	tests := []struct {
		s    string
		want int
	}{
		{
			s:    "01",
			want: 1,
		},
		{
			s:    "0100",
			want: 4,
		},
		{
			s:    "1000100",
			want: 7,
		},
		{
			s:    "01010",
			want: 4,
		},
	}
	for i, test := range tests {
		got := maxActiveSectionsAfterTrade(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
