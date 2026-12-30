package leetcode

import (
	"testing"
)

func TestLC826Examples(t *testing.T) {
	tests := []struct {
		difficulty []int
		profit     []int
		worker     []int
		want       int
	}{
		{
			difficulty: []int{2, 4, 6, 8, 10},
			profit:     []int{10, 20, 30, 40, 50},
			worker:     []int{4, 5, 6, 7},
			want:       100,
		},
		{
			difficulty: []int{85, 47, 57},
			profit:     []int{24, 66, 99},
			worker:     []int{40, 25, 25},
			want:       0,
		},
	}
	for i, test := range tests {
		got := maxProfitAssignment(test.difficulty, test.profit, test.worker)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
