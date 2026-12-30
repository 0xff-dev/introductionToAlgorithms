package leetcode

import (
	"testing"
)

func TestLC3186Examples(t *testing.T) {
	tests := []struct {
		power []int
		want  int64
	}{
		{
			power: []int{1, 1, 3, 4},
			want:  6,
		},
		{
			power: []int{7, 1, 6, 6},
			want:  13,
		},
	}
	for i, test := range tests {
		got := maximumTotalDamage(test.power)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
