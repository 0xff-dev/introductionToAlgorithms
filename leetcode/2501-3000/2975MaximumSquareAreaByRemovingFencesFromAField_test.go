package leetcode

import (
	"testing"
)

func TestLC2975Examples(t *testing.T) {
	tests := []struct {
		m       int
		n       int
		hFences []int
		vFences []int
		want    int
	}{
		{
			m:       4,
			n:       3,
			hFences: []int{2, 3},
			vFences: []int{2},
			want:    4,
		},
		{
			m:       6,
			n:       7,
			hFences: []int{2},
			vFences: []int{4},
			want:    -1,
		},
	}
	for i, test := range tests {
		got := maximizeSquareArea(test.m, test.n, test.hFences, test.vFences)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
