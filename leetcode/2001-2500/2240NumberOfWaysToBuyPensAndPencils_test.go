package leetcode

import (
	"testing"
)

func TestLC2240Examples(t *testing.T) {
	tests := []struct {
		total int
		cost1 int
		cost2 int
		want  int64
	}{
		{
			total: 20,
			cost1: 10,
			cost2: 5,
			want:  9,
		},
		{
			total: 5,
			cost1: 10,
			cost2: 10,
			want:  1,
		},
	}
	for i, test := range tests {
		got := waysToBuyPensPencils(test.total, test.cost1, test.cost2)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
