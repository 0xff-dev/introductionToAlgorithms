package leetcode

import (
	"testing"
)

func TestLC3582Examples(t *testing.T) {
	tests := []struct {
		caption string
		want    string
	}{
		{
			caption: "Leetcode daily streak achieved",
			want:    "#leetcodeDailyStreakAchieved",
		},
		{
			caption: "can I Go There",
			want:    "#canIGoThere",
		},
		{
			caption: "hhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhh",
			want:    "#hhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhh",
		},
	}
	for i, test := range tests {
		got := generateTag(test.caption)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
