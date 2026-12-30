package leetcode

import (
	"testing"
)

func TestLC2048Examples(t *testing.T) {
	tests := []struct {
		n    int
		want int
	}{
		{
			n:    1,
			want: 22,
		},
		{
			n:    1000,
			want: 1333,
		},
		{
			n:    3000,
			want: 3133,
		},
	}
	for i, test := range tests {
		got := nextBeautifulNumber(test.n)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
