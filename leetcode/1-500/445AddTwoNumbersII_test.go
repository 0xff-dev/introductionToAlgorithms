package leetcode

import "testing"

func TestAddTwoNumbersII(t *testing.T) {
	requireListValues(t, addTwoNumbers1(listFromValues(7, 2, 4, 3), listFromValues(5, 6, 4)), 7, 8, 0, 7)
	requireListValues(t, addTwoNumbers1(listFromValues(9, 9), listFromValues(1)), 1, 0, 0)
	requireListValues(t, addTwoNumbers1(listFromValues(0), listFromValues(0)), 0)
}
