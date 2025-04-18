package _50

func candy(ratings []int) int {
	/*
			for 数列
				len(数列)
				计算sum(数列） 动态计算

				max=

		好想看题解，但是我又觉得我应该自己做

		基于增减分区间，但是递减区间怎么计算，没想到，看题解吧
	*/

	/* 方法一
	两次遍历
	从左到右  +  从右到左
	好饿

	num[0] = 0
	for  从左到右
		if rat[i] > rat[i - 1]
			num[i] = num[i - 1] + 1
		else
			num[i] = 1

	for 右到左
		if rat[i] > rat[i + 1]
			num2[i] = num2[i + 1] + 1
		else
			num2[i] = 1
	*/
	l := len(ratings)
	num := make([]int, l)

	for i := 0; i < l; i++ {
		if i > 0 && ratings[i-1] < ratings[i] {
			num[i] = num[i-1] + 1
		} else {
			num[i] = 1
		}
	}

	sum, right := 0, 0

	for i := l - 1; i >= 0; i-- {
		if i < l-1 && ratings[i] > ratings[i+1] {
			right++
		} else {
			right = 1
		}
		sum += max(right, num[i])
	}
	return sum
}

/*
官方题解一
两次遍历
*/
func candy1(ratings []int) (ans int) {
	n := len(ratings)
	left := make([]int, n)
	for i, r := range ratings {
		if i > 0 && r > ratings[i-1] {
			left[i] = left[i-1] + 1
		} else {
			left[i] = 1
		}
	}
	right := 0
	for i := n - 1; i >= 0; i-- {
		if i < n-1 && ratings[i] > ratings[i+1] {
			right++
		} else {
			right = 1
		}
		ans += max(left[i], right)
	}
	return
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
