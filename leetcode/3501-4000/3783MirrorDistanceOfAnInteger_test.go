package leetcode

import "testing"

func TestMirrorDistance(t *testing.T) {
	if got := mirrorDistance(25); got != 27 {
		t.Errorf("mirrorDistance(25) = %v, want %v", got, 27)
	}
	if got := mirrorDistance(120); got != 99 {
		t.Errorf("mirrorDistance(120) = %v, want %v", got, 99)
	}
	if got := mirrorDistance(7); got != 0 {
		t.Errorf("mirrorDistance(7) = %v, want %v", got, 0)
	}
}
