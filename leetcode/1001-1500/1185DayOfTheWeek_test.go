package leetcode

import (
	"testing"
)

func TestLC1185Examples(t *testing.T) {
	tests := []struct {
		day   int
		month int
		year  int
		want  string
	}{
		{
			day:   31,
			month: 8,
			year:  2019,
			want:  "Saturday",
		},
		{
			day:   18,
			month: 7,
			year:  1999,
			want:  "Sunday",
		},
		{
			day:   15,
			month: 8,
			year:  1993,
			want:  "Sunday",
		},
	}
	for i, test := range tests {
		got := dayOfTheWeek(test.day, test.month, test.year)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
