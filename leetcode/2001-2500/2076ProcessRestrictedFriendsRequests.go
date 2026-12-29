package leetcode

type unionFind2076 struct {
	father []int
}

func (u *unionFind2076) find(x int) int {
	if u.father[x] != x {
		u.father[x] = u.find(u.father[x])
	}
	return u.father[x]
}
func (u *unionFind2076) union(x, y int) {
	fx, fy := u.find(x), u.find(y)
	if fx < fy {
		u.father[fy] = fx
	} else {
		u.father[fx] = fy
	}
}

func friendRequests(n int, restrictions [][]int, requests [][]int) []bool {
	ret := make([]bool, len(requests))
	u := &unionFind2076{father: make([]int, n)}
	for i := range n {
		u.father[i] = i
	}

	isValidUnion := func(fa, fb int) bool {
		for _, rest := range restrictions {
			f1, f2 := u.find(rest[0]), u.find(rest[1])
			if f1 == fa && f2 == fb || f1 == fb && f2 == fa {
				return false
			}
		}
		return true
	}
	for i, req := range requests {
		fa, fb := u.find(req[0]), u.find(req[1])
		if fa == fb {
			ret[i] = true
			continue
		}
		if isValidUnion(fa, fb) {
			u.union(fa, fb)
			ret[i] = true
		}
	}

	return ret
}
