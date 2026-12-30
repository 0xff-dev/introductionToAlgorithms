package leetcode

import (
	"slices"
	"testing"
)

func TestLC1170Examples(t *testing.T) {
	tests := []struct {
		queries []string
		words   []string
		want    []int
	}{
		{
			queries: []string{"cbd"},
			words:   []string{"zaaaz"},
			want:    []int{1},
		},
		{
			queries: []string{"bbb", "cc"},
			words:   []string{"a", "aa", "aaa", "aaaa"},
			want:    []int{1, 2},
		},
	}
	for i, test := range tests {
		got := numSmallerByFrequency(test.queries, test.words)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
