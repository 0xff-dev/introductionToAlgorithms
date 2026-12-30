package leetcode

import (
	"testing"
)

func TestLC1306Examples(t *testing.T) {
	tests := []struct {
		arr   []int
		start int
		want  bool
	}{
		{
			arr:   []int{4, 2, 3, 0, 3, 1, 2},
			start: 5,
			want:  true,
		},
		{
			arr:   []int{4, 2, 3, 0, 3, 1, 2},
			start: 0,
			want:  true,
		},
		{
			arr:   []int{3, 0, 2, 1, 2},
			start: 2,
			want:  false,
		},
	}
	for i, test := range tests {
		got := canReach(test.arr, test.start)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
