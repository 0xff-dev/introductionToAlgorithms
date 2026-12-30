package leetcode

import (
	"slices"
	"testing"
)

func TestLC784Examples(t *testing.T) {
	tests := []struct {
		s    string
		want []string
	}{
		{
			s:    "a1b2",
			want: []string{"a1b2", "a1B2", "A1b2", "A1B2"},
		},
		{
			s:    "3z4",
			want: []string{"3z4", "3Z4"},
		},
	}
	for i, test := range tests {
		got := letterCasePermutation(test.s)
		slices.Sort(got)
		slices.Sort(test.want)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
