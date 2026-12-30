package leetcode

import (
	"testing"
)

func TestLC2327Examples(t *testing.T) {
	tests := []struct {
		n      int
		delay  int
		forget int
		want   int
	}{
		{
			n:      6,
			delay:  2,
			forget: 4,
			want:   5,
		},
		{
			n:      4,
			delay:  1,
			forget: 3,
			want:   6,
		},
	}
	for i, test := range tests {
		got := peopleAwareOfSecret(test.n, test.delay, test.forget)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
