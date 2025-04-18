package _50

func canJump(nums []int) bool {
	for i := 0; i < len(nums); i++ {
		if nums[i] == 0 {
			if i == len(nums)-1 {
				return true
			}
			var flag int
			for j := i - 1; j >= 0; j-- {
				if nums[j] > i-j {
					i = j + nums[j] - 1
					flag = 1
					break
				}
			}
			if flag == 0 {
				return false
			}
		}
	}
	return true
}
