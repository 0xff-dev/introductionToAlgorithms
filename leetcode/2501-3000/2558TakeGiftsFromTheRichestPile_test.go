package leetcode

import (
	"testing"
)

func TestLC2558Examples(t *testing.T) {
	tests := []struct {
		gifts []int
		k     int
		want  int64
	}{
		{
			gifts: []int{25, 64, 9, 4, 100},
			k:     4,
			want:  29,
		},
		{
			gifts: []int{1, 1, 1, 1},
			k:     4,
			want:  4,
		},
	}
	for i, test := range tests {
		got := pickGifts(test.gifts, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
