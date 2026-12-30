package leetcode

import (
	"slices"
	"testing"
)

func TestLC1333Examples(t *testing.T) {
	tests := []struct {
		restaurants   [][]int
		veganFriendly int
		maxPrice      int
		maxDistance   int
		want          []int
	}{
		{
			restaurants:   [][]int{{1, 4, 1, 40, 10}, {2, 8, 0, 50, 5}, {3, 8, 1, 30, 4}, {4, 10, 0, 10, 3}, {5, 1, 1, 15, 1}},
			veganFriendly: 1,
			maxPrice:      50,
			maxDistance:   10,
			want:          []int{3, 1, 5},
		},
		{
			restaurants:   [][]int{{1, 4, 1, 40, 10}, {2, 8, 0, 50, 5}, {3, 8, 1, 30, 4}, {4, 10, 0, 10, 3}, {5, 1, 1, 15, 1}},
			veganFriendly: 0,
			maxPrice:      50,
			maxDistance:   10,
			want:          []int{4, 3, 2, 1, 5},
		},
		{
			restaurants:   [][]int{{1, 4, 1, 40, 10}, {2, 8, 0, 50, 5}, {3, 8, 1, 30, 4}, {4, 10, 0, 10, 3}, {5, 1, 1, 15, 1}},
			veganFriendly: 0,
			maxPrice:      30,
			maxDistance:   3,
			want:          []int{4, 5},
		},
	}
	for i, test := range tests {
		got := filterRestaurants(test.restaurants, test.veganFriendly, test.maxPrice, test.maxDistance)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
