package leetcode

import (
	"testing"
)

func TestLC709Examples(t *testing.T) {
	tests := []struct {
		s    string
		want string
	}{
		{
			s:    "Hello",
			want: "hello",
		},
		{
			s:    "here",
			want: "here",
		},
		{
			s:    "LOVELY",
			want: "lovely",
		},
	}
	for i, test := range tests {
		got := toLowerCase(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
