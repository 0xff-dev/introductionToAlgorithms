package leetcode

import (
	"testing"
)

func TestLC1598Examples(t *testing.T) {
	tests := []struct {
		logs []string
		want int
	}{
		{
			logs: []string{"d1/", "d2/", "../", "d21/", "./"},
			want: 2,
		},
		{
			logs: []string{"d1/", "d2/", "./", "d3/", "../", "d31/"},
			want: 3,
		},
		{
			logs: []string{"d1/", "../", "../", "../"},
			want: 0,
		},
	}
	for i, test := range tests {
		got := minOperations1598(test.logs)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
