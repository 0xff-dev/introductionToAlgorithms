package leetcode

import (
	"slices"
	"testing"
)

func TestLC3161Examples(t *testing.T) {
	tests := []struct {
		queries [][]int
		want    []bool
	}{
		{
			queries: [][]int{{1, 2}, {2, 3, 3}, {2, 3, 1}, {2, 2, 2}},
			want:    []bool{false, true, true},
		},
	}
	for i, test := range tests {
		got := getResults3161(test.queries)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
