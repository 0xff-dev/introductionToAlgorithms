package leetcode

import (
	"testing"
)

func TestLC2301Examples(t *testing.T) {
	tests := []struct {
		s        string
		sub      string
		mappings [][]byte
		want     bool
	}{
		{
			s:        "fool3e7bar",
			sub:      "leet",
			mappings: [][]byte{{'e', '3'}, {'t', '7'}, {'t', '8'}},
			want:     true,
		},
		{
			s:        "fooleetbar",
			sub:      "f00l",
			mappings: [][]byte{{'o', '0'}},
			want:     false,
		},
		{
			s:        "Fool33tbaR",
			sub:      "leetd",
			mappings: [][]byte{{'e', '3'}, {'t', '7'}, {'t', '8'}, {'d', 'b'}, {'p', 'b'}},
			want:     true,
		},
	}
	for i, test := range tests {
		got := matchReplacement(test.s, test.sub, test.mappings)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
