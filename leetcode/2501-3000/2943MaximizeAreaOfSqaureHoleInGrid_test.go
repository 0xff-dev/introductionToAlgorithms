package leetcode

import "testing"

func TestLC2943Examples(t *testing.T) {
	for i, test := range []struct {
		n     int
		m     int
		hBars []int
		vBars []int
		want  int
	}{
		{
			n:     2,
			m:     1,
			hBars: []int{2, 3},
			vBars: []int{2},
			want:  4,
		},
		{
			n:     1,
			m:     1,
			hBars: []int{2},
			vBars: []int{2},
			want:  4,
		},
		{
			n:     2,
			m:     3,
			hBars: []int{2, 3},
			vBars: []int{2, 4},
			want:  4,
		},
	} {
		got := maximizeSquareHoleArea(test.n, test.m, test.hBars, test.vBars)
		want := test.want
		if got != want {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
