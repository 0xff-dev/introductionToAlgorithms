package leetcode

import (
	"testing"
)

func TestLC3964Examples(t *testing.T) {
	tests := []struct {
		lights []int
		want   int
	}{
		{
			lights: []int{0, 0, 0, 0},
			want:   2,
		},
		{
			lights: []int{0, 0, 0, 2, 0},
			want:   1,
		},
	}
	for i, test := range tests {
		got := minLights(test.lights)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
