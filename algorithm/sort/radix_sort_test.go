package sort

import (
	"cmp"
	"fmt"
	"math/rand"
	"slices"
	"testing"
)

func genSignedSlice(n int, seed int64) []int {
	rng := rand.New(rand.NewSource(seed))
	s := make([]int, n)
	for i := range s {
		s[i] = rng.Int() - rng.Int()
	}
	return s
}

func TestRadixSortASC(t *testing.T) {
	sizes := []int{0, 1, 2, 16, 1000, 50000}
	for _, n := range sizes {
		src := genSignedSlice(n, int64(n)+42)
		want := slices.Clone(src)
		slices.Sort(want)

		RadixSort(src, false)
		if !slices.Equal(src, want) {
			t.Fatalf("size %d mismatch", n)
		}
	}
}

func TestRadixSortDESC(t *testing.T) {
	sizes := []int{0, 1, 2, 16, 1000, 50000}
	for _, n := range sizes {
		src := genSignedSlice(n, int64(n)+42)
		want := slices.Clone(src)
		slices.SortFunc(want, func(a, b int) int {
			return -cmp.Compare(a, b)
		})

		RadixSort(src, true)
		if !slices.Equal(src, want) {
			t.Fatalf("size %d mismatch, src: %v, want: %v", n, src, want)
		}
	}
}

func BenchmarkSortComparison(b *testing.B) {
	sizes := []int{100, 1_000, 10_000, 100_000, 1_000_000}

	for _, n := range sizes {
		base := genSignedSlice(n, int64(n))

		b.Run(fmt.Sprintf("Radix_N=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				in := slices.Clone(base)
				RadixSort(in, false)
			}
		})

		b.Run(fmt.Sprintf("StdSlicesSort_N=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				in := slices.Clone(base)
				slices.Sort(in)
			}
		})
	}
}
