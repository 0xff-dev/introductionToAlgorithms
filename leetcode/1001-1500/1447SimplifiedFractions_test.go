package leetcode

import (
	"slices"
	"testing"
)

func TestLC1447Examples(t *testing.T) {
	tests := []struct {
		n    int
		want []string
	}{
		{
			n:    2,
			want: []string{"1/2"},
		},
		{
			n:    3,
			want: []string{"1/2", "1/3", "2/3"},
		},
		{
			n:    4,
			want: []string{"1/2", "1/3", "1/4", "2/3", "3/4"},
		},
	}
	for i, test := range tests {
		got := simplifiedFractions(test.n)
		slices.Sort(got)
		slices.Sort(test.want)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
