package leetcode

import (
	"slices"
	"testing"
)

func TestLC884Examples(t *testing.T) {
	tests := []struct {
		s1   string
		s2   string
		want []string
	}{
		{
			s1:   "this apple is sweet",
			s2:   "this apple is sour",
			want: []string{"sweet", "sour"},
		},
		{
			s1:   "apple apple",
			s2:   "banana",
			want: []string{"banana"},
		},
	}
	for i, test := range tests {
		got := uncommonFromSentences(test.s1, test.s2)
		slices.Sort(got)
		slices.Sort(test.want)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
