package leetcode

import (
	"testing"
)

func TestLC2126Examples(t *testing.T) {
	tests := []struct {
		mass      int
		asteroids []int
		want      bool
	}{
		{
			mass:      10,
			asteroids: []int{3, 9, 19, 5, 21},
			want:      true,
		},
		{
			mass:      5,
			asteroids: []int{4, 9, 23, 4},
			want:      false,
		},
	}
	for i, test := range tests {
		got := asteroidsDestroyed(test.mass, test.asteroids)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
