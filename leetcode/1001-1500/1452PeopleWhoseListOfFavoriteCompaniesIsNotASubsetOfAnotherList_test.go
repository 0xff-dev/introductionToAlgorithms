package leetcode

import (
	"slices"
	"testing"
)

func TestLC1452Examples(t *testing.T) {
	tests := []struct {
		favoriteCompanies [][]string
		want              []int
	}{
		{
			favoriteCompanies: [][]string{{"leetcode", "google", "facebook"}, {"google", "microsoft"}, {"google", "facebook"}, {"google"}, {"amazon"}},
			want:              []int{0, 1, 4},
		},
		{
			favoriteCompanies: [][]string{{"leetcode", "google", "facebook"}, {"leetcode", "amazon"}, {"facebook", "google"}},
			want:              []int{0, 1},
		},
		{
			favoriteCompanies: [][]string{{"leetcode"}, {"google"}, {"facebook"}, {"amazon"}},
			want:              []int{0, 1, 2, 3},
		},
	}
	for i, test := range tests {
		got := peopleIndexes(test.favoriteCompanies)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
