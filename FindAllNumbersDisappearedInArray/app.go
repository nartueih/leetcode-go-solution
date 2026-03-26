package main
import "log"

func findDisappearedNumbers(nums []int) []int {
    n := len(nums)
	count := make([]int, n + 1)
	result := []int{}
	for _, num := range nums {
		count[num]++
	}
	for i := 1; i <= n; i++ {
		if count[i] == 0 {
			result = append(result, i)
		}
	}
	return result
}

func main() {
	nums := []int{4,3,2,7,8,2,3,1}

	log.Println(findDisappearedNumbers(nums))
}