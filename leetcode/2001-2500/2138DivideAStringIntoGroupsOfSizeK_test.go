package leetcode

import (
	"slices"
	"testing"
)

func TestLC2138Examples(t *testing.T) {
	tests := []struct {
		s    string
		k    int
		fill byte
		want []string
	}{
		{
			s:    "abcdefghi",
			k:    3,
			fill: 'x',
			want: []string{"abc", "def", "ghi"},
		},
		{
			s:    "abcdefghij",
			k:    3,
			fill: 'x',
			want: []string{"abc", "def", "ghi", "jxx"},
		},
	}
	for i, test := range tests {
		got := divideString(test.s, test.k, test.fill)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
