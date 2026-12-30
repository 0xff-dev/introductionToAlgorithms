package leetcode

import (
	"slices"
	"testing"
)

func TestLC986Examples(t *testing.T) {
	tests := []struct {
		firstList  [][]int
		secondList [][]int
		want       [][]int
	}{
		{
			firstList:  [][]int{{0, 2}, {5, 10}, {13, 23}, {24, 25}},
			secondList: [][]int{{1, 5}, {8, 12}, {15, 24}, {25, 26}},
			want:       [][]int{{1, 2}, {5, 5}, {8, 10}, {15, 23}, {24, 24}, {25, 25}},
		},
		{
			firstList:  [][]int{{1, 3}, {5, 9}},
			secondList: [][]int{},
			want:       [][]int{},
		},
	}
	for i, test := range tests {
		got := intervalIntersection(test.firstList, test.secondList)
		if !slices.EqualFunc(got, test.want, slices.Equal[[]int]) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
