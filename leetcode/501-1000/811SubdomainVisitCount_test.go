package leetcode

import (
	"slices"
	"testing"
)

func TestLC811Examples(t *testing.T) {
	tests := []struct {
		cpdomains []string
		want      []string
	}{
		{
			cpdomains: []string{"9001 discuss.leetcode.com"},
			want:      []string{"9001 leetcode.com", "9001 discuss.leetcode.com", "9001 com"},
		},
		{
			cpdomains: []string{"900 google.mail.com", "50 yahoo.com", "1 intel.mail.com", "5 wiki.org"},
			want:      []string{"901 mail.com", "50 yahoo.com", "900 google.mail.com", "5 wiki.org", "5 org", "1 intel.mail.com", "951 com"},
		},
	}
	for i, test := range tests {
		got := subdomainVisits(test.cpdomains)
		slices.Sort(got)
		slices.Sort(test.want)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
