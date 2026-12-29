package stringmatch

// NativeMatch returns the byte offsets of all matches, including overlaps.
// An empty pattern matches at every byte boundary.
func NativeMatch(pattern, text string) []int {
	matches := make([]int, 0)
	for start := 0; start <= len(text)-len(pattern); start++ {
		if text[start:start+len(pattern)] == pattern {
			matches = append(matches, start)
		}
	}
	return matches
}

// RabinKarp returns the same byte offsets as NativeMatch using a rolling hash.
func RabinKarp(pattern, text string) []int {
	size := len(pattern)
	if size == 0 || size > len(text) {
		return NativeMatch(pattern, text)
	}

	const base uint64 = 257
	var patternHash, windowHash uint64
	highestPower := uint64(1)
	for i := 0; i < size; i++ {
		patternHash = patternHash*base + uint64(pattern[i])
		windowHash = windowHash*base + uint64(text[i])
		if i+1 < size {
			highestPower *= base
		}
	}

	matches := make([]int, 0)
	last := len(text) - size
	for start := 0; start <= last; start++ {
		if patternHash == windowHash && text[start:start+size] == pattern {
			matches = append(matches, start)
		}
		if start < last {
			windowHash = (windowHash-uint64(text[start])*highestPower)*base + uint64(text[start+size])
		}
	}
	return matches
}

// KMP returns the same byte offsets as NativeMatch using a prefix table.
func KMP(pattern, text string) []int {
	if len(pattern) == 0 || len(pattern) > len(text) {
		return NativeMatch(pattern, text)
	}

	prefix := make([]int, len(pattern))
	for i, matched := 1, 0; i < len(pattern); i++ {
		for matched > 0 && pattern[i] != pattern[matched] {
			matched = prefix[matched-1]
		}
		if pattern[i] == pattern[matched] {
			matched++
		}
		prefix[i] = matched
	}

	matches := make([]int, 0)
	for i, matched := 0, 0; i < len(text); i++ {
		for matched > 0 && text[i] != pattern[matched] {
			matched = prefix[matched-1]
		}
		if text[i] == pattern[matched] {
			matched++
		}
		if matched == len(pattern) {
			matches = append(matches, i+1-matched)
			matched = prefix[matched-1]
		}
	}
	return matches
}
