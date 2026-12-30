package leetcode

import (
	"testing"
)

func TestLC3228Examples(t *testing.T) {
	tests := []struct {
		s    string
		want int
	}{
		{
			s:    "1001101",
			want: 4,
		},
		{
			s:    "00111",
			want: 0,
		},
	}
	for i, test := range tests {
		got := maxOperations3228(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
