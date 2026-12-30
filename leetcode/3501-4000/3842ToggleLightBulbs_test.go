package leetcode

import (
	"slices"
	"testing"
)

func TestLC3842Examples(t *testing.T) {
	for i, test := range []struct {
		bulbs []int
		want  []int
	}{
		{
			bulbs: []int{10, 30, 20, 10},
			want:  []int{20, 30},
		},
		{
			bulbs: []int{100, 100},
			want:  []int{},
		},
	} {
		got := toggleLightBulbs(test.bulbs)
		want := test.want
		if !slices.Equal(got, want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
