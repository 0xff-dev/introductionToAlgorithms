package leetcode

import (
	"testing"
)

func TestLC2108Examples(t *testing.T) {
	tests := []struct {
		words []string
		want  string
	}{
		{
			words: []string{"abc", "car", "ada", "racecar", "cool"},
			want:  "ada",
		},
		{
			words: []string{"notapalindrome", "racecar"},
			want:  "racecar",
		},
		{
			words: []string{"def", "ghi"},
			want:  "",
		},
	}
	for i, test := range tests {
		got := firstPalindrome(test.words)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
