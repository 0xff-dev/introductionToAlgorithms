package leetcode

import (
	"slices"
	"testing"
)

func TestLC1882Examples(t *testing.T) {
	tests := []struct {
		servers []int
		tasks   []int
		want    []int
	}{
		{
			servers: []int{3, 3, 2},
			tasks:   []int{1, 2, 3, 2, 1, 2},
			want:    []int{2, 2, 0, 2, 1, 2},
		},
		{
			servers: []int{5, 1, 4, 3, 2},
			tasks:   []int{2, 1, 2, 4, 5, 2, 1},
			want:    []int{1, 4, 1, 4, 1, 3, 2},
		},
	}
	for i, test := range tests {
		got := assignTasks(test.servers, test.tasks)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
