package leetcode

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

func formatSide(mul int, hasOuter bool) string {
	if !hasOuter {
		return ""
	}
	return strconv.Itoa(mul)
}

func minimizeResult(expression string) string {
	a, b, _ := strings.Cut(expression, "+")
	n1, _ := strconv.Atoi(a)
	n2, _ := strconv.Atoi(b)

	minRet := math.MaxInt32
	ret := ""

	for b1 := 10; ; b1 *= 10 {
		leftMul := n1 / b1
		leftAdd := n1 % b1
		hasLeftOuter := b1 <= n1
		if !hasLeftOuter {
			leftMul = 1
			leftAdd = n1
		}
		for b2 := 10; ; b2 *= 10 {
			rightAdd := n2 / b2
			rightMul := n2 % b2
			hasRightOuter := b2 <= n2
			if !hasRightOuter {
				rightAdd = n2
				rightMul = 1
			}

			val := leftMul * (leftAdd + rightAdd) * rightMul
			if val < minRet {
				minRet = val
				ret = fmt.Sprintf(
					"%s(%d+%d)%s",
					formatSide(leftMul, hasLeftOuter),
					leftAdd,
					rightAdd,
					formatSide(rightMul, hasRightOuter),
				)
			}

			if !hasRightOuter {
				break
			}
		}

		if !hasLeftOuter {
			break
		}
	}

	return ret
}
