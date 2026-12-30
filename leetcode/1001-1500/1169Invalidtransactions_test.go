package leetcode

import (
	"slices"
	"testing"
)

func TestLC1169Examples(t *testing.T) {
	tests := []struct {
		transactions []string
		want         []string
	}{
		{
			transactions: []string{"alice,20,800,mtv", "alice,50,100,beijing"},
			want:         []string{"alice,20,800,mtv", "alice,50,100,beijing"},
		},
		{
			transactions: []string{"alice,20,800,mtv", "alice,50,1200,mtv"},
			want:         []string{"alice,50,1200,mtv"},
		},
		{
			transactions: []string{"alice,20,800,mtv", "bob,50,1200,mtv"},
			want:         []string{"bob,50,1200,mtv"},
		},
	}
	for i, test := range tests {
		got := invalidTransactions(test.transactions)
		slices.Sort(got)
		slices.Sort(test.want)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
