package solution

import (
	"math"
)

func characterReplacement(s string, k int) int {
	positions := letterPositions(s)
	maxPerLetter := make(map[rune]int)
	for l, v := range positions {
		maxPerLetter[l] = 0
		for i := range v {
			for j := i + 1; j < len(v); j++ {
				span := v[j] - v[i] + 1
				have := j - i + 1
				replace := span - have
				newMax := min(len(s), have+k)
				if replace <= k && maxPerLetter[l] < newMax {
					maxPerLetter[l] = newMax
				}
			}
		}
	}

	max := math.MinInt
	for _, v := range maxPerLetter {
		if max < v {
			max = v
		}
	}

	return max
}

func letterPositions(s string) map[rune][]int {
	positions := make(map[rune][]int)
	for i, x := range s {
		positions[x] = append(positions[x], i)
	}

	return positions
}
