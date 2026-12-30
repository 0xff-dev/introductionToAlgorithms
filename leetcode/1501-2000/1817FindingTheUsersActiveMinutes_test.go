package leetcode

import (
	"slices"
	"testing"
)

func TestLC1817Examples(t *testing.T) {
	tests := []struct {
		logs [][]int
		k    int
		want []int
	}{
		{
			logs: [][]int{{0, 5}, {1, 2}, {0, 2}, {0, 5}, {1, 3}},
			k:    5,
			want: []int{0, 2, 0, 0, 0},
		},
		{
			logs: [][]int{{1, 1}, {2, 2}, {2, 3}},
			k:    4,
			want: []int{1, 1, 0, 0},
		},
	}
	for i, test := range tests {
		got := findingUsersActiveMinutes(test.logs, test.k)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
