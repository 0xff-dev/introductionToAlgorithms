package leetcode

import (
	"testing"
)

func TestLC1281Examples(t *testing.T) {
	tests := []struct {
		n    int
		want int
	}{
		{
			n:    234,
			want: 15,
		},
		{
			n:    4421,
			want: 21,
		},
	}
	for i, test := range tests {
		got := subtractProductAndSum(test.n)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
