func maxSubArray(nums []int) int {
	ans, sum := nums[0], 0

	for _, num := range nums {
		if sum < 0 {
			sum = 0
		}
		sum += num

		if sum > ans {
			ans = sum
		}
	}

	return ans
}

func maxSubArray(nums []int) int {
	dp := make([]int, len(nums)) // stores the max subarray sum ending at index i
	dp[0] = nums[0]

	maxSum := dp[0]

	for i := 1; i < len(nums); i++ {
		if nums[i] > dp[i-1]+nums[i] { // start fresh
			dp[i] = nums[i]
		} else { // extend on the prev
			dp[i] = dp[i-1] + nums[i]
		}

		if dp[i] > maxSum {
			maxSum = dp[i]
		}
	}

	return maxSum
}
