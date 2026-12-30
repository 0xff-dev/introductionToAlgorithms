package leetcode

import (
	"slices"
	"testing"
)

func TestFindWords(t *testing.T) {
	got := findWords([]string{"Hello", "Alaska", "Dad", "Peace"})
	want := []string{"Alaska", "Dad"}
	if !slices.Equal(got, want) {
		t.Errorf("findWords([]string{\"Hello\", \"Alaska\", \"Dad\", \"Peace\"}) = %v, want %v", got, want)
	}

	got = findWords([]string{"omk"})
	want = []string{}
	if !slices.Equal(got, want) {
		t.Errorf("findWords([]string{\"omk\"}) = %v, want %v", got, want)
	}

}
