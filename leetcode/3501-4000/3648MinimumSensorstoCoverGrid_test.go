package leetcode

import "testing"

func TestLC3648Examples(t *testing.T) {
	for i, test := range []struct {
		n    int
		m    int
		k    int
		want int
	}{
		{
			n:    5,
			m:    5,
			k:    1,
			want: 4,
		},
		{
			n:    2,
			m:    2,
			k:    2,
			want: 1,
		},
	} {
		got := minSensors(test.n, test.m, test.k)
		want := test.want
		if got != want {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
