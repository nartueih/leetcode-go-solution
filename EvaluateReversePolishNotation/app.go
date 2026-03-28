package main

import (
	"fmt"
	"strconv"
)

func evalRPN(tokens []string) int {
	result := []int{}
	for _, token := range tokens {
		switch token {
		case "+", "-", "*", "/":
			b := result[len(result)-1]
			result = result[:len(result)-1]
			a := result[len(result)-1]
			result = result[:len(result)-1]
			switch token {
			case "+":
				result = append(result, a+b)
			case "-":
				result = append(result, a-b)
			case "*":
				result = append(result, a*b)
			case "/":
				result = append(result, a/b)
			}
		default:
			num, _ := strconv.Atoi(token)
			result = append(result, num)
		}

	}

	return result[0]
}

func main() {
	tokens := []string{"2", "1", "+", "3", "*"}
	fmt.Println(evalRPN(tokens))
}