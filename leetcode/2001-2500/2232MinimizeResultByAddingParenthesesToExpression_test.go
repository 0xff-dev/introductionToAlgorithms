package leetcode

import (
	"strconv"
	"strings"
	"testing"
)

func TestMinimizeResult(t *testing.T) {
	for _, test := range []struct {
		expression string
		want       int
	}{
		{"247+38", 170},
		{"12+34", 20},
		{"999+999", 1998},
		{"1+1", 2},
	} {
		got := minimizeResult(test.expression)
		open := strings.IndexByte(got, '(')
		plus := strings.IndexByte(got, '+')
		close := strings.IndexByte(got, ')')
		if open < 0 || plus <= open+1 || close <= plus+1 ||
			got[:open]+got[open+1:close]+got[close+1:] != test.expression {
			t.Fatalf("minimizeResult(%q) returned an invalid expression %q", test.expression, got)
		}
		val := func(part string) int {
			if part == "" {
				return 1
			}
			number, err := strconv.Atoi(part)
			if err != nil {
				t.Fatalf("invalid integer %q in %q", part, got)
			}
			return number
		}
		value := val(got[:open]) * (val(got[open+1:plus]) + val(got[plus+1:close])) * val(got[close+1:])
		if value != test.want {
			t.Errorf("%s = %d, want %d", got, value, test.want)
		}
	}
}
