package solution

import (
	"math"
)

func findPeakElement(nums []int) int {
	result := findPeakElem(nums, 0)
	return result
}

func findPeakElem(nums []int, offset int) int {
	midpoint := (len(nums) - 1) / 2
	leftNum := at(nums, midpoint-1)
	rightNum := at(nums, midpoint+1)
	midpointNum := nums[midpoint]

	if leftNum < midpointNum && rightNum < midpointNum {
		return midpoint + offset
	}

	if leftNum > midpointNum {
		return findPeakElem(nums[:midpoint], offset)
	}

	if rightNum > midpointNum {
		return findPeakElem(nums[midpoint+1:], midpoint+1+offset)
	}

	return -1
}

func at(nums []int, pos int) int {
	if pos < 0 || pos >= len(nums) {
		return math.MinInt
	}

	return nums[pos]
}
