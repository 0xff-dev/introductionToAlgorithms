package leetcode

import (
	"slices"
	"testing"
)

func TestLC1418Examples(t *testing.T) {
	tests := []struct {
		orders [][]string
		want   [][]string
	}{
		{
			orders: [][]string{{"David", "3", "Ceviche"}, {"Corina", "10", "Beef Burrito"}, {"David", "3", "Fried Chicken"}, {"Carla", "5", "Water"}, {"Carla", "5", "Ceviche"}, {"Rous", "3", "Ceviche"}},
			want:   [][]string{{"Table", "Beef Burrito", "Ceviche", "Fried Chicken", "Water"}, {"3", "0", "2", "1", "0"}, {"5", "0", "1", "0", "1"}, {"10", "1", "0", "0", "0"}},
		},
		{
			orders: [][]string{{"James", "12", "Fried Chicken"}, {"Ratesh", "12", "Fried Chicken"}, {"Amadeus", "12", "Fried Chicken"}, {"Adam", "1", "Canadian Waffles"}, {"Brianna", "1", "Canadian Waffles"}},
			want:   [][]string{{"Table", "Canadian Waffles", "Fried Chicken"}, {"1", "2", "0"}, {"12", "0", "3"}},
		},
		{
			orders: [][]string{{"Laura", "2", "Bean Burrito"}, {"Jhon", "2", "Beef Burrito"}, {"Melissa", "2", "Soda"}},
			want:   [][]string{{"Table", "Bean Burrito", "Beef Burrito", "Soda"}, {"2", "1", "1", "1"}},
		},
	}
	for i, test := range tests {
		got := displayTable(test.orders)
		if !slices.EqualFunc(got, test.want, slices.Equal[[]string]) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
