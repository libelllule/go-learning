package timetobuy

func maxProfitOpt(prices []int) int {
	var maxProfit int
	currentMinPrice := prices[0]
	for _, val := range prices {
		currentMinPrice = min(val, currentMinPrice)
		maxProfit = max(maxProfit, val-currentMinPrice)
	}
	return maxProfit
}
func maxProfit(prices []int) int {
	var maxProfit int
	currentMinPrice := 10001
	for _, val := range prices {
		if val < currentMinPrice {
			currentMinPrice = val
		}
		if dif := val - currentMinPrice; dif > maxProfit {
			maxProfit = dif
		}
	}
	return maxProfit
}
