package leetcode

import (
	"testing"
)

func TestLC1009Examples(t *testing.T) {
	tests := []struct {
		num  int
		want int
	}{
		{
			num:  5,
			want: 2,
		},
		{
			num:  7,
			want: 0,
		},
		{
			num:  10,
			want: 5,
		},
	}
	for i, test := range tests {
		got := bitwiseComplement(test.num)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
