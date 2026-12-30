package leetcode

import (
	"slices"
	"testing"
)

func TestLC3756Examples(t *testing.T) {
	tests := []struct {
		s       string
		queries [][]int
		want    []int
	}{
		{
			s:       "10203004",
			queries: [][]int{{0, 7}, {1, 3}, {4, 6}},
			want:    []int{12340, 4, 9},
		},
		{
			s:       "1000",
			queries: [][]int{{0, 3}, {1, 1}},
			want:    []int{1, 0},
		},
		{
			s:       "9876543210",
			queries: [][]int{{0, 9}},
			want:    []int{444444137},
		},
	}
	for i, test := range tests {
		got := sumAndMultiply3756(test.s, test.queries)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
