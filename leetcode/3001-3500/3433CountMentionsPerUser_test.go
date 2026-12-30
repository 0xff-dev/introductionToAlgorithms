package leetcode

import (
	"slices"
	"testing"
)

func TestLC3433Examples(t *testing.T) {
	tests := []struct {
		numberOfUsers int
		events        [][]string
		want          []int
	}{
		{
			numberOfUsers: 2,
			events:        [][]string{{"MESSAGE", "10", "id1 id0"}, {"OFFLINE", "11", "0"}, {"MESSAGE", "71", "HERE"}},
			want:          []int{2, 2},
		},
		{
			numberOfUsers: 2,
			events:        [][]string{{"MESSAGE", "10", "id1 id0"}, {"OFFLINE", "11", "0"}, {"MESSAGE", "12", "ALL"}},
			want:          []int{2, 2},
		},
		{
			numberOfUsers: 2,
			events:        [][]string{{"OFFLINE", "10", "0"}, {"MESSAGE", "12", "HERE"}},
			want:          []int{0, 1},
		},
	}
	for i, test := range tests {
		got := countMentions(test.numberOfUsers, test.events)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
