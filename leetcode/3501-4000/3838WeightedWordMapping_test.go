package leetcode

import (
	"testing"
)

func TestLC3838Examples(t *testing.T) {
	tests := []struct {
		words   []string
		weights []int
		want    string
	}{
		{
			words:   []string{"abcd", "def", "xyz"},
			weights: []int{5, 3, 12, 14, 1, 2, 3, 2, 10, 6, 6, 9, 7, 8, 7, 10, 8, 9, 6, 9, 9, 8, 3, 7, 7, 2},
			want:    "rij",
		},
		{
			words:   []string{"a", "b", "c"},
			weights: []int{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1},
			want:    "yyy",
		},
		{
			words:   []string{"abcd"},
			weights: []int{7, 5, 3, 4, 3, 5, 4, 9, 4, 2, 2, 7, 10, 2, 5, 10, 6, 1, 2, 2, 4, 1, 3, 4, 4, 5},
			want:    "g",
		},
	}
	for i, test := range tests {
		got := mapWordWeights(test.words, test.weights)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
