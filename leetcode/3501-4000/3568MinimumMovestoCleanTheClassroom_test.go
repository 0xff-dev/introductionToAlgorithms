package leetcode

import (
	"testing"
)

func TestLC3568Examples(t *testing.T) {
	tests := []struct {
		classroom []string
		energy    int
		want      int
	}{
		{
			classroom: []string{"S.", "XL"},
			energy:    2,
			want:      2,
		},
		{
			classroom: []string{"LS", "RL"},
			energy:    4,
			want:      3,
		},
		{
			classroom: []string{"L.S", "RXL"},
			energy:    3,
			want:      -1,
		},
	}
	for i, test := range tests {
		got := minMoves3568(test.classroom, test.energy)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
