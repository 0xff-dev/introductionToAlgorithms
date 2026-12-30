package leetcode

import (
	"testing"
)

func TestLC2825Examples(t *testing.T) {
	tests := []struct {
		str1 string
		str2 string
		want bool
	}{
		{
			str1: "abc",
			str2: "ad",
			want: true,
		},
		{
			str1: "zc",
			str2: "ad",
			want: true,
		},
		{
			str1: "ab",
			str2: "d",
			want: false,
		},
	}
	for i, test := range tests {
		got := canMakeSubsequence(test.str1, test.str2)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
