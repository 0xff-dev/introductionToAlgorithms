package leetcode

import (
	"slices"
	"testing"
)

func TestAlertNames(t *testing.T) {
	names := []string{"dan", "amy", "bob", "dan", "amy", "bob", "dan", "amy", "bob"}
	times := []string{"11:00", "11:01", "09:40", "10:59", "10:30", "09:30", "10:00", "10:00", "10:15"}
	want := []string{"bob", "dan"}
	if got := alertNames(names, times); !slices.Equal(got, want) {
		t.Fatalf("alertNames = %v, want %v", got, want)
	}
}
