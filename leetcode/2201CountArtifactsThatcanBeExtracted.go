package leetcode

func digArtifacts(n int, artifacts [][]int, dig [][]int) int {
	cov := make(map[[2]int]struct{})
	for _, d := range dig {
		cov[[2]int{d[0], d[1]}] = struct{}{}
	}
	var (
		ret   int
		found bool
	)
	for _, art := range artifacts {
		found = true
		for i := art[0]; i <= art[2]; i++ {
			for j := art[1]; j <= art[3]; j++ {
				if _, ok := cov[[2]int{i, j}]; !ok {
					found = false
					break
				}
			}
		}
		if found {
			ret++
		}
	}
	return ret
}
