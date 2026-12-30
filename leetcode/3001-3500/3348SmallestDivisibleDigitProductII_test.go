package leetcode

import (
	"testing"
)

func TestLC3348Examples(t *testing.T) {
	tests := []struct {
		num  string
		t    int64
		want string
	}{
		{
			num:  "1234",
			t:    256,
			want: "1488",
		},
		{
			num:  "12355",
			t:    50,
			want: "12355",
		},
		{
			num:  "11111",
			t:    26,
			want: "-1",
		},
	}
	for i, test := range tests {
		got := smallestNumber3348(test.num, test.t)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
