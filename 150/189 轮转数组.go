package _50

func rotate(nums []int, k int) {
	n := len(nums)
	k = k % n
	count := n
	var index1, index2 int = 0, 0
	var tmp1, tmp2 = 0, nums[index1]

	for count > 0 {
		index2 = (index1 + k) % n
		tmp1 = nums[index2]
		nums[index2] = tmp2
		tmp2 = tmp1
		index1 = index2

		count--
	}
}
