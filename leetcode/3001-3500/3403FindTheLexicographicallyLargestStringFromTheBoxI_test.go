package leetcode

import (
	"testing"
)

func TestLC3403Examples(t *testing.T) {
	tests := []struct {
		word       string
		numFriends int
		want       string
	}{
		{
			word:       "dbca",
			numFriends: 2,
			want:       "dbc",
		},
		{
			word:       "gggg",
			numFriends: 4,
			want:       "g",
		},
	}
	for i, test := range tests {
		got := answerString(test.word, test.numFriends)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
