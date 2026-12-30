package leetcode

import (
	"testing"
)

func TestLC593Examples(t *testing.T) {
	tests := []struct {
		p1   []int
		p2   []int
		p3   []int
		p4   []int
		want bool
	}{
		{
			p1:   []int{0, 0},
			p2:   []int{1, 1},
			p3:   []int{1, 0},
			p4:   []int{0, 1},
			want: true,
		},
		{
			p1:   []int{0, 0},
			p2:   []int{1, 1},
			p3:   []int{1, 0},
			p4:   []int{0, 12},
			want: false,
		},
		{
			p1:   []int{1, 0},
			p2:   []int{-1, 0},
			p3:   []int{0, 1},
			p4:   []int{0, -1},
			want: true,
		},
	}
	for i, test := range tests {
		got := validSquare(test.p1, test.p2, test.p3, test.p4)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
