package leetcode

import (
	"testing"
)

func TestLC2375Examples(t *testing.T) {
	tests := []struct {
		pattern string
		want    string
	}{
		{
			pattern: "IIIDIDDD",
			want:    "123549876",
		},
		{
			pattern: "DDD",
			want:    "4321",
		},
	}
	for i, test := range tests {
		got := smallestNumber(test.pattern)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
