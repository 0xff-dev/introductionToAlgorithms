package leetcode

import "testing"

func TestContainsNearbyDuplicate(t *testing.T) {
	if got := containsNearbyDuplicate([]int{1, 2, 3, 1}, 3); got != true {
		t.Errorf("containsNearbyDuplicate([]int{1, 2, 3, 1}, 3) = %v, want %v", got, true)
	}
	if got := containsNearbyDuplicate([]int{1, 2, 3, 1}, 2); got != false {
		t.Errorf("containsNearbyDuplicate([]int{1, 2, 3, 1}, 2) = %v, want %v", got, false)
	}
	if got := containsNearbyDuplicate([]int{1, 1}, 0); got != false {
		t.Errorf("containsNearbyDuplicate([]int{1, 1}, 0) = %v, want %v", got, false)
	}
}
