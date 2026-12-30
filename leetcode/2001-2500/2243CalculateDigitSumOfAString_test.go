package leetcode

import (
	"testing"
)

func TestLC2243Examples(t *testing.T) {
	tests := []struct {
		s    string
		k    int
		want string
	}{
		{
			s:    "11111222223",
			k:    3,
			want: "135",
		},
		{
			s:    "00000000",
			k:    3,
			want: "000",
		},
	}
	for i, test := range tests {
		got := digitSum(test.s, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
