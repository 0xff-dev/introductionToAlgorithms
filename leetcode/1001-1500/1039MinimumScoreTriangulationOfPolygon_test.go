package leetcode

import (
	"testing"
)

func TestLC1039Examples(t *testing.T) {
	tests := []struct {
		values []int
		want   int
	}{
		{
			values: []int{1, 2, 3},
			want:   6,
		},
		{
			values: []int{3, 7, 4, 5},
			want:   144,
		},
		{
			values: []int{1, 3, 1, 4, 1, 5},
			want:   13,
		},
	}
	for i, test := range tests {
		got := minScoreTriangulation(test.values)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
