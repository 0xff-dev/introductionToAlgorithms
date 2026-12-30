package leetcode

import (
	"testing"
)

func TestLC2490Examples(t *testing.T) {
	tests := []struct {
		sentence string
		want     bool
	}{
		{
			sentence: "leetcode exercises sound delightful",
			want:     true,
		},
		{
			sentence: "eetcode",
			want:     true,
		},
		{
			sentence: "Leetcode is cool",
			want:     false,
		},
	}
	for i, test := range tests {
		got := isCircularSentence(test.sentence)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
