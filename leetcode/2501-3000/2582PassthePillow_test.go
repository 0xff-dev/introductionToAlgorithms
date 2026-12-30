package leetcode

import (
	"testing"
)

func TestLC2582Examples(t *testing.T) {
	tests := []struct {
		n    int
		time int
		want int
	}{
		{
			n:    4,
			time: 5,
			want: 2,
		},
		{
			n:    3,
			time: 2,
			want: 3,
		},
	}
	for i, test := range tests {
		got := passThePillow(test.n, test.time)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
