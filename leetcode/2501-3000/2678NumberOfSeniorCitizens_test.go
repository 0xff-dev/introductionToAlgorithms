package leetcode

import (
	"testing"
)

func TestLC2678Examples(t *testing.T) {
	tests := []struct {
		details []string
		want    int
	}{
		{
			details: []string{"7868190130M7522", "5303914400F9211", "9273338290F4010"},
			want:    2,
		},
		{
			details: []string{"1313579440F2036", "2921522980M5644"},
			want:    0,
		},
	}
	for i, test := range tests {
		got := countSeniors(test.details)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
