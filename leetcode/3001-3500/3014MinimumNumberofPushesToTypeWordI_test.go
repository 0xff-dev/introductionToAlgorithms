package leetcode

import (
	"testing"
)

func TestLC3014Examples(t *testing.T) {
	tests := []struct {
		word string
		want int
	}{
		{
			word: "abcde",
			want: 5,
		},
		{
			word: "xycdefghij",
			want: 12,
		},
	}
	for i, test := range tests {
		got := minimumPushes3014(test.word)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
