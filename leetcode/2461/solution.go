package solution

func maximumSubarraySum(nums []int, k int) int64 {
	maxSum := int64(0)

	subarray := make(map[int]int)

	for i := 0; i < k-1; i++ {
		subarray[nums[i]]++
	}

	l := 0
	r := k - 1

	for r < len(nums) {
		subarray[nums[r]]++

		hasNonUniqueNumbers := false
		subarraySum := int64(0)
		for k, v := range subarray {
			if v > 0 {
				subarraySum += int64(k)
			}
			if v > 1 {
				hasNonUniqueNumbers = true
			}
		}

		if !hasNonUniqueNumbers {
			maxSum = max(maxSum, subarraySum)
		}

		subarray[nums[l]]--
		r++
		l++
	}

	return maxSum
}
