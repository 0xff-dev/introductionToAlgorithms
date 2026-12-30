package datastructure

import "testing"

func TestTrieTree(t *testing.T) {
	var root TrieNode
	for _, word := range []string{"word", "tomorrow", "today", "word", "", "today!", "猫", "Word"} {
		root.Insert(word)
	}
	for word, want := range map[string]int{"word": 2, "wo": 0, "today": 1, "today!": 0, "猫": 0, "Word": 0, "": 1} {
		if got := root.Search(word); got != want {
			t.Errorf("Search(%q) = %d, want %d", word, got, want)
		}
	}
}
