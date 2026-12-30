package leetcode

import (
	"testing"
)

func TestLC1552Examples(t *testing.T) {
	tests := []struct {
		position []int
		m        int
		want     int
	}{
		{
			position: []int{1, 2, 3, 4, 7},
			m:        3,
			want:     3,
		},
		{
			position: []int{5, 4, 3, 2, 1, 1000000000},
			m:        2,
			want:     999999999,
		},
	}
	for i, test := range tests {
		got := maxDistance1552(test.position, test.m)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
