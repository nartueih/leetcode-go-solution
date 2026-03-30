package main

import "log"

func finalPrices(prices []int) []int {
	n := len(prices)
	result := make([]int, n)
	copy(result, prices)
	stack := []int{}
	for i := 0; i < n; i++ {
		for len(stack) > 0 && prices[i] <= prices[stack[len(stack)-1]] {
			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			result[top] = prices[top] - prices[i]
		}
		stack = append(stack, i)
	}
	return result

}

func main() {
	prices := []int{8, 4, 6, 2, 3}
	result := finalPrices(prices)
	log.Println(result)
}
