package leetcode

import (
	"testing"
)

func TestLC2698Examples(t *testing.T) {
	tests := []struct {
		n    int
		want int
	}{
		{
			n:    10,
			want: 182,
		},
		{
			n:    37,
			want: 1478,
		},
	}
	for i, test := range tests {
		got := punishmentNumber(test.n)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
