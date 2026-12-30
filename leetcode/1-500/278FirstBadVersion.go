package leetcode

// firstBadVersion takes the judge's version predicate as an argument so it can
// also be run locally.
func firstBadVersion(n int, isBadVersion func(int) bool) int {
	left, right := 1, n
	for left < right {
		mid := left + (right-left)/2
		if isBadVersion(mid) {
			right = mid
		} else {
			left = mid + 1
		}
	}
	return left
}
