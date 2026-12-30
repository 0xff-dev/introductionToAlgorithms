package leetcode

import (
	"testing"
)

func TestLC819Examples(t *testing.T) {
	tests := []struct {
		paragraph string
		banned    []string
		want      string
	}{
		{
			paragraph: "Bob hit a ball, the hit BALL flew far after it was hit.",
			banned:    []string{"hit"},
			want:      "ball",
		},
		{
			paragraph: "a.",
			banned:    []string{},
			want:      "a",
		},
	}
	for i, test := range tests {
		got := mostCommonWord(test.paragraph, test.banned)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
