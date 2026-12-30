package leetcode

import (
	"slices"
	"testing"
)

func TestLC1311Examples(t *testing.T) {
	tests := []struct {
		watchedVideos [][]string
		friends       [][]int
		id            int
		level         int
		want          []string
	}{
		{
			watchedVideos: [][]string{{"A", "B"}, {"C"}, {"B", "C"}, {"D"}},
			friends:       [][]int{{1, 2}, {0, 3}, {0, 3}, {1, 2}},
			id:            0,
			level:         1,
			want:          []string{"B", "C"},
		},
		{
			watchedVideos: [][]string{{"A", "B"}, {"C"}, {"B", "C"}, {"D"}},
			friends:       [][]int{{1, 2}, {0, 3}, {0, 3}, {1, 2}},
			id:            0,
			level:         2,
			want:          []string{"D"},
		},
	}
	for i, test := range tests {
		got := watchedVideosByFriends(test.watchedVideos, test.friends, test.id, test.level)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
