package leetcode

import (
	"testing"
)

func TestLC1451Examples(t *testing.T) {
	tests := []struct {
		text string
		want string
	}{
		{
			text: "Leetcode is cool",
			want: "Is cool leetcode",
		},
		{
			text: "Keep calm and code on",
			want: "On and keep calm code",
		},
		{
			text: "To be or not to be",
			want: "To be or to be not",
		},
	}
	for i, test := range tests {
		got := arrangeWords(test.text)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
