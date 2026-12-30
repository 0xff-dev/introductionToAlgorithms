package leetcode

import (
	"testing"
)

func TestLC2075Examples(t *testing.T) {
	tests := []struct {
		encodedText string
		rows        int
		want        string
	}{
		{
			encodedText: "ch   ie   pr",
			rows:        3,
			want:        "cipher",
		},
		{
			encodedText: "iveo    eed   l te   olc",
			rows:        4,
			want:        "i love leetcode",
		},
		{
			encodedText: "coding",
			rows:        1,
			want:        "coding",
		},
	}
	for i, test := range tests {
		got := decodeCiphertext(test.encodedText, test.rows)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
