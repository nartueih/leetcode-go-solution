package main

import "fmt"

func buildArray(target []int, n int) []string {
	result := []string{}
	j := 0

	for i := 1; i <= n; i++ {
		
		result = append(result, "Push")

		if j < len(target) && target[j] == i {
			j++
		} else {
			result = append(result, "Pop")
		}

		if j == len(target) {
			break
		}
	}

	return result
}

func main() {
	target := []int{1, 3}
	n := 3
	fmt.Println(buildArray(target, n))
}