package leetcode

import "testing"

func TestLC3894Examples(t *testing.T) {
	for i, test := range []struct {
		timer int
		want  string
	}{
		{
			timer: 60,
			want:  "Red",
		},
		{
			timer: 5,
			want:  "Invalid",
		},
	} {
		got := trafficSignal(test.timer)
		want := test.want
		if got != want {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
