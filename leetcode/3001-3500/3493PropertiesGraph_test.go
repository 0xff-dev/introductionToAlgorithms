package leetcode

import (
	"testing"
)

func TestLC3493Examples(t *testing.T) {
	tests := []struct {
		properties [][]int
		k          int
		want       int
	}{
		{
			properties: [][]int{{1, 2}, {1, 1}, {3, 4}, {4, 5}, {5, 6}, {7, 7}},
			k:          1,
			want:       3,
		},
		{
			properties: [][]int{{1, 2, 3}, {2, 3, 4}, {4, 3, 5}},
			k:          2,
			want:       1,
		},
		{
			properties: [][]int{{1, 1}, {1, 1}},
			k:          2,
			want:       2,
		},
	}
	for i, test := range tests {
		got := numberOfComponents(test.properties, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
