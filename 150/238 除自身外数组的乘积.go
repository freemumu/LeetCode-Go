package _50

func productExceptSelf(nums []int) []int {
	length := len(nums)
	L, R, answer := make([]int, length), make([]int, length), make([]int, length)

	// Initial L, 计算 nums[i]所有左边元素的乘积
	L[0] = 1

	for i := 0; i < length-1; i++ {
		L[i+1] = L[i] * nums[i]
	}

	// Initial R, 计算 nums[i]所有右边元素的乘积
	R[length-1] = 1
	for i := length - 1; i >= 1; i-- {
		R[i-1] = R[i] * nums[i]
	}

	// 将 L[i] * R[i]
	for i := 0; i < length; i++ {
		answer[i] = L[i] * R[i]
	}
	return answer
}

//		动态构造L、R
//
//	 空间复杂度 O(1)
func productExceptSelf2(nums []int) []int {
	length := len(nums)
	answer := make([]int, length)

	// 计算 index:i 右侧元素乘积
	answer[0] = 1
	for i := 1; i < length; i++ {
		answer[i] = nums[i-1] * answer[i-1]
	}

	// 动态计算 index:i 左侧乘积，并乘以右侧乘积
	R := 1
	for i := length - 1; i >= 0; i-- {
		answer[i] = answer[i] * R
		R *= nums[i]
	}
	return answer
}
