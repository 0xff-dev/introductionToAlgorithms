package leetcode

import (
	"math"
	"math/rand"
	"testing"
)

func TestEarliestFinishTime(t *testing.T) {
	checkEarliestFinishTime(t, earliestFinishTime)
}

func checkEarliestFinishTime(t *testing.T, solve func([]int, []int, []int, []int) int) {
	t.Helper()
	random := rand.New(rand.NewSource(3633))
	for range 200 {
		landStart := make([]int, random.Intn(5)+1)
		landDuration := make([]int, len(landStart))
		waterStart := make([]int, random.Intn(5)+1)
		waterDuration := make([]int, len(waterStart))
		for i := range landStart {
			landStart[i], landDuration[i] = random.Intn(20)+1, random.Intn(10)+1
		}
		for i := range waterStart {
			waterStart[i], waterDuration[i] = random.Intn(20)+1, random.Intn(10)+1
		}
		want := math.MaxInt
		for i, land := range landStart {
			for j, water := range waterStart {
				landFirst := max(land+landDuration[i], water) + waterDuration[j]
				waterFirst := max(water+waterDuration[j], land) + landDuration[i]
				want = min(want, landFirst, waterFirst)
			}
		}
		if got := solve(landStart, landDuration, waterStart, waterDuration); got != want {
			t.Fatalf("finish time for land %v/%v and water %v/%v = %d, want %d", landStart, landDuration, waterStart, waterDuration, got, want)
		}
	}
}
