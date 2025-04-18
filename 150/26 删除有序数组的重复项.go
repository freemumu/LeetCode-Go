package _50

import "fmt"

func removeDuplicates2(nums []int) int {
	lens := len(nums)
	newIndex := 0
	for i := 0; i < lens-1; i++ {
		if nums[i] != nums[i+1] {
			newIndex++
			if i != 0 {
				nums[newIndex] = nums[i+1]
			}
		}
	}

	fmt.Printf("nums: %#v\n", nums)
	return newIndex + 1
}
