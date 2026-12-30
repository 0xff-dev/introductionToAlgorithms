package leetcode

import (
	"testing"
)

func TestLC1455Examples(t *testing.T) {
	tests := []struct {
		sentence   string
		searchWord string
		want       int
	}{
		{
			sentence:   "i love eating burger",
			searchWord: "burg",
			want:       4,
		},
		{
			sentence:   "this problem is an easy problem",
			searchWord: "pro",
			want:       2,
		},
		{
			sentence:   "i am tired",
			searchWord: "you",
			want:       -1,
		},
	}
	for i, test := range tests {
		got := isPrefixOfWord(test.sentence, test.searchWord)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
