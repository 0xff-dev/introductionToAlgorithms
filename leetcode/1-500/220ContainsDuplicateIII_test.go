package leetcode

import "testing"

func TestContainsNearbyAlmostDuplicate(t *testing.T) {
	if got := containsNearbyAlmostDuplicate([]int{1, 2, 3, 1}, 3, 0); got != true {
		t.Errorf("containsNearbyAlmostDuplicate([]int{1, 2, 3, 1}, 3, 0) = %v, want %v", got, true)
	}
	if got := containsNearbyAlmostDuplicate([]int{1, 5, 9, 1, 5, 9}, 2, 3); got != false {
		t.Errorf("containsNearbyAlmostDuplicate([]int{1, 5, 9, 1, 5, 9}, 2, 3) = %v, want %v", got, false)
	}
	if got := containsNearbyAlmostDuplicate([]int{-3, -1}, 1, 2); got != true {
		t.Errorf("containsNearbyAlmostDuplicate([]int{-3, -1}, 1, 2) = %v, want %v", got, true)
	}
}
