package leetcode

import (
	"testing"
)

func TestLC1399Examples(t *testing.T) {
	tests := []struct {
		n    int
		want int
	}{
		{
			n:    13,
			want: 4,
		},
		{
			n:    2,
			want: 2,
		},
	}
	for i, test := range tests {
		got := countLargestGroup(test.n)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
