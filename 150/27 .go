package _50

import (
	"sort"
)

func removeElement(nums []int, val int) int {
	sort.Ints(nums)

	numsLen := len(nums)
	beginIndex := numsLen
	endIndex := numsLen
	for i := 0; i < numsLen; i++ {
		if nums[i] == val {
			beginIndex = i
			break
		}
	}

	for i := 0; i < numsLen; i++ {
		if nums[i] > val {
			endIndex = i
			break
		}
	}
	//fmt.Printf("endIndex:%v, beginIndex: %v", endIndex, beginIndex)
	k := numsLen
	if endIndex-beginIndex > 0 {
		k = numsLen - (endIndex - beginIndex)
	}

	for i := beginIndex; i < k; i++ {
		nums[i] = nums[i+endIndex-beginIndex]
	}
	return k
}
