package leetcode

import (
	"testing"
)

func TestLC3863Examples(t *testing.T) {
	tests := []struct {
		s    string
		want int
	}{
		{
			s:    "dog",
			want: 1,
		},
		{
			s:    "card",
			want: 2,
		},
		{
			s:    "gf",
			want: -1,
		},
	}
	for i, test := range tests {
		got := minOperations3863(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
