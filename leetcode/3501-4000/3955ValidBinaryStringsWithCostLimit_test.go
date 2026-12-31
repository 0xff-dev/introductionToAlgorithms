package leetcode

import (
	"reflect"
	"testing"
)

func TestGenerateValidStrings(t *testing.T) {
	n, k := 3, 1
	got := []string{"000", "010", "100"}
	if r := generateValidStrings(n, k); !reflect.DeepEqual(r, got) {
		t.Fatalf("expect %v got %v", got, r)
	}

	n, k = 1, 0
	got = []string{"0", "1"}
	if r := generateValidStrings(n, k); !reflect.DeepEqual(r, got) {
		t.Fatalf("expect %v got %v", got, r)
	}
}
