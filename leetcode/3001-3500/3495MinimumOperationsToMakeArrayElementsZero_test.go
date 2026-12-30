package leetcode

import (
	"testing"
)

func TestLC3495Examples(t *testing.T) {
	tests := []struct {
		queries [][]int
		want    int64
	}{
		{
			queries: [][]int{{1, 2}, {2, 4}},
			want:    3,
		},
		{
			queries: [][]int{{2, 6}},
			want:    4,
		},
	}
	for i, test := range tests {
		got := minOperations3495(test.queries)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
