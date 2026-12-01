package solution

import (
	"sort"
)

func asMap(nums []int) map[int][]int {
	x := make(map[int][]int)
	for i, v := range nums {
		x[v] = append(x[v], i)
	}

	return x
}

func twoSum(nums []int, target int) []int {
	numMap := asMap(nums)
	sort.Ints(nums)
	l := 0
	r := len(nums) - 1

	for nums[l]+nums[r] != target {
		if nums[l]+nums[r] > target {
			r--
		}
		if nums[l]+nums[r] < target {
			l++
		}
	}
	if nums[l] == nums[r] {
		return numMap[nums[l]][:2]
	}
	return []int{numMap[nums[l]][0], numMap[nums[r]][0]}
}
