package leetcode

import (
	"slices"
	"testing"
)

func TestLC599Examples(t *testing.T) {
	tests := []struct {
		list1 []string
		list2 []string
		want  []string
	}{
		{
			list1: []string{"Shogun", "Tapioca Express", "Burger King", "KFC"},
			list2: []string{"Piatti", "The Grill at Torrey Pines", "Hungry Hunter Steakhouse", "Shogun"},
			want:  []string{"Shogun"},
		},
		{
			list1: []string{"Shogun", "Tapioca Express", "Burger King", "KFC"},
			list2: []string{"KFC", "Shogun", "Burger King"},
			want:  []string{"Shogun"},
		},
		{
			list1: []string{"happy", "sad", "good"},
			list2: []string{"sad", "happy", "good"},
			want:  []string{"sad", "happy"},
		},
	}
	for i, test := range tests {
		got := findRestaurant(test.list1, test.list2)
		slices.Sort(got)
		slices.Sort(test.want)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
