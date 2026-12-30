package leetcode

import (
	"slices"
	"testing"
)

func TestLC2115Examples(t *testing.T) {
	tests := []struct {
		recipes     []string
		ingredients [][]string
		supplies    []string
		want        []string
	}{
		{
			recipes:     []string{"bread"},
			ingredients: [][]string{{"yeast", "flour"}},
			supplies:    []string{"yeast", "flour", "corn"},
			want:        []string{"bread"},
		},
		{
			recipes:     []string{"bread", "sandwich"},
			ingredients: [][]string{{"yeast", "flour"}, {"bread", "meat"}},
			supplies:    []string{"yeast", "flour", "meat"},
			want:        []string{"bread", "sandwich"},
		},
		{
			recipes:     []string{"bread", "sandwich", "burger"},
			ingredients: [][]string{{"yeast", "flour"}, {"bread", "meat"}, {"sandwich", "meat", "bread"}},
			supplies:    []string{"yeast", "flour", "meat"},
			want:        []string{"bread", "sandwich", "burger"},
		},
	}
	for i, test := range tests {
		got := findAllRecipes(test.recipes, test.ingredients, test.supplies)
		slices.Sort(got)
		slices.Sort(test.want)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
