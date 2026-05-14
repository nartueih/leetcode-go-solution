package main
import "log"

func Max(a, b int) int {
	if a > b {
		return a
	}else {
		return b
	}
}

func mergeAlternately(word1 string, word2 string) string {
    runes1 := []rune(word1)
	runes2 := []rune(word2)
	n, m := len(runes1), len(runes2)
	result := make([]rune, 0, n + m)
	for i := 0; i < Max(n, m); i++ {
		if i < n {
			result = append(result, runes1[i])
		}
		if i < m {
			result = append(result, runes2[i])
		}
	}
	return string(result)
}

func main() {

}
