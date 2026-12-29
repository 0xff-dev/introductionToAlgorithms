package leetcode

import "testing"

func TestGroupThePeople(t *testing.T) {
	for _, sizes := range [][]int{
		{3, 3, 3, 3, 3, 1, 3},
		{2, 1, 3, 3, 3, 2},
	} {
		seen := make([]bool, len(sizes))
		for _, group := range groupThePeople(sizes) {
			for _, person := range group {
				if person < 0 || person >= len(sizes) || seen[person] || sizes[person] != len(group) {
					t.Fatalf("invalid group %v for sizes %v", group, sizes)
				}
				seen[person] = true
			}
		}
		for person, grouped := range seen {
			if !grouped {
				t.Fatalf("person %d was not grouped for sizes %v", person, sizes)
			}
		}
	}
}
