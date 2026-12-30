package leetcode

import (
	"testing"
)

func TestLC507Examples(t *testing.T) {
	tests := []struct {
		num  int
		want bool
	}{
		{
			num:  28,
			want: true,
		},
		{
			num:  7,
			want: false,
		},
	}
	for i, test := range tests {
		got := checkPerfectNumber(test.num)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
