package _50

import "math"

func maxProfit(prices []int) int {
	len := len(prices)
	minPrices := make([]int, len)
	minPrice := math.MaxInt

	for i := 0; i < len-1; i++ {
		minPrices[i] = minPrice
		if prices[i] < minPrice {
			minPrices[i] = prices[i]
			minPrice = prices[i]
		}
	}

	maxL := 0
	for i := len - 1; i > 0; i-- {
		if prices[i]-minPrices[i-1] > maxL {
			maxL = prices[i] - minPrices[i-1]
		}
	}
	return maxL
}
