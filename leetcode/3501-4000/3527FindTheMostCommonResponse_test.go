package leetcode

import (
	"testing"
)

func TestLC3527Examples(t *testing.T) {
	tests := []struct {
		responses [][]string
		want      string
	}{
		{
			responses: [][]string{{"good", "ok", "good", "ok"}, {"ok", "bad", "good", "ok", "ok"}, {"good"}, {"bad"}},
			want:      "good",
		},
		{
			responses: [][]string{{"good", "ok", "good"}, {"ok", "bad"}, {"bad", "notsure"}, {"great", "good"}},
			want:      "bad",
		},
	}
	for i, test := range tests {
		got := findCommonResponse(test.responses)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
