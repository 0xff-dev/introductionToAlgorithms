package leetcode

import (
	"slices"
	"testing"
)

func TestLC830Examples(t *testing.T) {
	tests := []struct {
		s    string
		want [][]int
	}{
		{
			s:    "abbxxxxzzy",
			want: [][]int{{3, 6}},
		},
		{
			s:    "abc",
			want: [][]int{},
		},
		{
			s:    "abcdddeeeeaabbbcd",
			want: [][]int{{3, 5}, {6, 9}, {12, 14}},
		},
	}
	for i, test := range tests {
		got := largeGroupPositions(test.s)
		if !slices.EqualFunc(got, test.want, slices.Equal[[]int]) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
