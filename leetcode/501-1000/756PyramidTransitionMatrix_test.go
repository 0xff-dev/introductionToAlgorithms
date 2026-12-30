package leetcode

import (
	"testing"
)

func TestLC756Examples(t *testing.T) {
	tests := []struct {
		bottom  string
		allowed []string
		want    bool
	}{
		{
			bottom:  "BCD",
			allowed: []string{"BCC", "CDE", "CEA", "FFF"},
			want:    true,
		},
		{
			bottom:  "AAAA",
			allowed: []string{"AAB", "AAC", "BCD", "BBE", "DEF"},
			want:    false,
		},
	}
	for i, test := range tests {
		got := pyramidTransition(test.bottom, test.allowed)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
