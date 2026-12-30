package leetcode

import (
	"testing"
)

func TestLC564Examples(t *testing.T) {
	tests := []struct {
		n    string
		want string
	}{
		{
			n:    "123",
			want: "121",
		},
		{
			n:    "1",
			want: "0",
		},
	}
	for i, test := range tests {
		got := nearestPalindromic(test.n)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
