package main

import (
	"fmt"
	"strconv"
	"strings"
)

func exclusiveTime(n int, logs []string) []int {
	result := make([]int, n)
	stack := []int{}
	prevTime := 0
	for _, log := range logs {
		parts := strings.Split(log, ":")
		id, _ := strconv.Atoi(parts[0])
		action := parts[1]
		time, _ := strconv.Atoi(parts[2])
		if action == "start" {
			if len(stack) > 0 {
				topId := stack[len(stack)-1]
				result[topId] += time - prevTime
			}
			stack = append(stack, id)
			prevTime = time
		} else {
			topId := stack[len(stack)-1]
			result[topId] += time - prevTime + 1
			stack = stack[:len(stack)-1]
			prevTime = time + 1
		}

	}
	return result
}

func main() {
	// Test với Example 1
	n1 := 2
	logs1 := []string{"0:start:0", "1:start:2", "1:end:5", "0:end:6"}
	fmt.Println("Example 1:", exclusiveTime(n1, logs1)) // Kết quả kỳ vọng: [3 4]

	// Test với Example 3
	n3 := 2
	logs3 := []string{"0:start:0", "0:start:2", "0:end:5", "1:start:6", "1:end:6", "0:end:7"}
	fmt.Println("Example 3:", exclusiveTime(n3, logs3)) // Kết quả kỳ vọng: [7 1]
}