package _50

import "fmt"

func merge(nums1 []int, m int, nums2 []int, n int) {
	//从后往前
	i := m - 1
	if i < 0 {
		i = 0
	}
	j := n - 1
	mergeIndex := m + n - 1

	if m > 0 && n > 0 {
		for i >= 0 && j >= 0 {
			if nums1[i] >= nums2[j] {
				nums1[mergeIndex] = nums1[i]
				i--
			} else {
				nums1[mergeIndex] = nums2[j]
				j--
			}
			mergeIndex--
		}

	}
	fmt.Printf("nums1:%#v, mergeIndex:%v\n", nums1, mergeIndex)
	if j >= 0 && mergeIndex >= 0 {
		for ii := j; ii >= 0; ii-- {
			nums1[mergeIndex] = nums2[ii]
			mergeIndex--
		}
	}

	fmt.Printf("%#v\n", nums1)
	return
}
