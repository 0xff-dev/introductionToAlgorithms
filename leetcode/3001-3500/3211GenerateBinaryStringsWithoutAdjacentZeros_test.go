package leetcode

import (
	"slices"
	"testing"
)

func TestLC3211Examples(t *testing.T) {
	tests := []struct {
		n    int
		want []string
	}{
		{
			n:    3,
			want: []string{"010", "011", "101", "110", "111"},
		},
		{
			n:    1,
			want: []string{"0", "1"},
		},
	}
	for i, test := range tests {
		got := validStrings(test.n)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
