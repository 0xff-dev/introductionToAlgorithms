package leetcode

import (
	"testing"
)

func TestLC1859Examples(t *testing.T) {
	tests := []struct {
		s    string
		want string
	}{
		{
			s:    "is2 sentence4 This1 a3",
			want: "This is a sentence",
		},
		{
			s:    "Myself2 Me1 I4 and3",
			want: "Me Myself and I",
		},
	}
	for i, test := range tests {
		got := sortSentence(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
