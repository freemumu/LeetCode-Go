package _50

import "fmt"

func maxProfit2(prices []int) int {
	length := len(prices) + 1
	maxProf := make([]int, length)

	for i := 2; i < length; i++ {
		for j := 1; j < i; j++ {
			tmp := maxProf[j]
			if prices[i-1]-prices[j-1] > 0 {
				tmp += prices[i-1] - prices[j-1]
			}
			if maxProf[i] < tmp {
				maxProf[i] = tmp
			}
		}
	}
	//fmt.Printf("%#v\n", maxProf)
	return maxProf[length-1]
}

// 动态规划
func maxProfit3(prices []int) int {
	length := len(prices)
	dp := make([][2]int, length*2)
	dp[0][1] = -prices[0]
	for i := 1; i < length; i++ {
		dp[i][1] = twoNumMax(dp[i-1][1], dp[i-1][0]-prices[i])
		dp[i][0] = twoNumMax(dp[i-1][0], dp[i-1][1]+prices[i])
	}

	fmt.Printf("%#v\n", dp)
	return dp[length-1][0]
}

func twoNumMax(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// 贪心
func maxProfit4(prices []int) int {
	maxProfit := 0
	for i := 1; i < len(prices); i++ {
		maxProfit += twoNumMax(0, prices[i]-prices[i-1])
	}
	return maxProfit
}
