package leetcode

import (
	"testing"
)

func TestLC1328Examples(t *testing.T) {
	tests := []struct {
		palindrome string
		want       string
	}{
		{
			palindrome: "abccba",
			want:       "aaccba",
		},
		{
			palindrome: "a",
			want:       "",
		},
	}
	for i, test := range tests {
		got := breakPalindrome(test.palindrome)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
