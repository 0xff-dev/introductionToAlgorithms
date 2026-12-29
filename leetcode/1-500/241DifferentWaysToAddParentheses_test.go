package leetcode

import (
	"slices"
	"testing"
)

func TestDiffWaysToCompute(t *testing.T) {
	e := "2-1-1"
	exp := []int{0, 2}
	r := diffWaysToCompute(e)
	slices.Sort(r)
	if !slices.Equal(exp, r) {
		t.Fatalf("expect %v get %v", exp, r)
	}
	e = "2*3-4*5"
	exp = []int{-34, -14, -10, -10, 10}
	r = diffWaysToCompute(e)
	slices.Sort(r)
	if !slices.Equal(exp, r) {
		t.Fatalf("expect %v get %v", exp, r)
	}
}
