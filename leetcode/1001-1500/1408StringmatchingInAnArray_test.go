package leetcode

import (
	"slices"
	"testing"
)

func TestLC1408Examples(t *testing.T) {
	tests := []struct {
		words []string
		want  []string
	}{
		{
			words: []string{"mass", "as", "hero", "superhero"},
			want:  []string{"as", "hero"},
		},
		{
			words: []string{"leetcode", "et", "code"},
			want:  []string{"et", "code"},
		},
		{
			words: []string{"blue", "green", "bu"},
			want:  []string{},
		},
	}
	for i, test := range tests {
		got := stringMatching(test.words)
		slices.Sort(got)
		slices.Sort(test.want)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
