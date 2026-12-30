package leetcode

import (
	"testing"
)

func TestLC2060Examples(t *testing.T) {
	tests := []struct {
		s1   string
		s2   string
		want bool
	}{
		{
			s1:   "internationalization",
			s2:   "i18n",
			want: true,
		},
		{
			s1:   "l123e",
			s2:   "44",
			want: true,
		},
		{
			s1:   "a5b",
			s2:   "c5b",
			want: false,
		},
	}
	for i, test := range tests {
		got := possiblyEquals(test.s1, test.s2)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
