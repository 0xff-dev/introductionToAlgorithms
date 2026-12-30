package leetcode

import (
	"slices"
	"testing"
)

func TestAccountsMerge(t *testing.T) {
	accounts := [][]string{
		{"John", "alpha@example.com", "beta@example.com"},
		{"John", "gamma@example.com", "delta@example.com"},
		{"John", "beta@example.com", "gamma@example.com"},
		{"John", "other@example.com"},
		{"Alice", "alice@example.com"},
	}
	want := [][]string{
		{"Alice", "alice@example.com"},
		{"John", "alpha@example.com", "beta@example.com", "delta@example.com", "gamma@example.com"},
		{"John", "other@example.com"},
	}
	got := accountsMerge(accounts)
	slices.SortFunc(got, slices.Compare[[]string])
	if !slices.EqualFunc(got, want, slices.Equal[[]string]) {
		t.Fatalf("merged accounts = %v, want %v", got, want)
	}
}
