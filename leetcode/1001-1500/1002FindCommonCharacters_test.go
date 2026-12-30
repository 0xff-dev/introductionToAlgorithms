package leetcode

import (
	"slices"
	"testing"
)

func TestLC1002Examples(t *testing.T) {
	tests := []struct {
		words []string
		want  []string
	}{
		{
			words: []string{"bella", "label", "roller"},
			want:  []string{"e", "l", "l"},
		},
		{
			words: []string{"cool", "lock", "cook"},
			want:  []string{"c", "o"},
		},
	}
	for i, test := range tests {
		got := commonChars(test.words)
		slices.Sort(got)
		slices.Sort(test.want)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
