package leetcode

import (
	"testing"
)

func TestLC2999Examples(t *testing.T) {
	tests := []struct {
		start  int64
		finish int64
		limit  int
		s      string
		want   int64
	}{
		{
			start:  1,
			finish: 6000,
			limit:  4,
			s:      "124",
			want:   5,
		},
		{
			start:  15,
			finish: 215,
			limit:  6,
			s:      "10",
			want:   2,
		},
		{
			start:  1000,
			finish: 2000,
			limit:  4,
			s:      "3000",
			want:   0,
		},
	}
	for i, test := range tests {
		got := numberOfPowerfulInt(test.start, test.finish, test.limit, test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
