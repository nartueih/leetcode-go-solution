package main

func findErrorNums(nums []int) []int {
    n := len(nums)
	var dup, missing int
	count := make([]int, n + 1)
	for _, value := range nums {
		count[value]++
	}
	for i := 1; i <= n; i++ {
		if count[i] == 2 {
			dup = i
		} else if count[i] == 0 {
			missing = i
		}
	}
	return []int{dup, missing}

}

func main() {
	nums := []int{1, 2, 2, 4}
	result := findErrorNums(nums)
	println(result[0], result[1])
	
}