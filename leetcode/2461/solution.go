package solution

func maximumSubarraySum(nums []int, k int) int64 {
	maxSum := int64(0)

	subarray := make(map[int]int)
	subarraySum := int64(0)
	for i := 0; i < k-1; i++ {
		subarray[nums[i]]++
		subarraySum += int64(nums[i])
	}

	l := 0
	r := k - 1

	for r < len(nums) {
		subarray[nums[r]]++
		subarraySum += int64(nums[r])

		if len(subarray) == k {
			maxSum = max(maxSum, subarraySum)
		}

		subarray[nums[l]]--
		subarraySum -= int64(nums[l])
		if subarray[nums[l]] <= 0 {
			delete(subarray, nums[l])
		}
		r++
		l++
	}

	return maxSum
}
