package main 
import "fmt"
func canPlaceFlowers(flowerbed []int, n int) bool {
    count := 0
    length := len(flowerbed)
    for i := 0; i < length; i++ {
        leftEmpty := (i == 0 || flowerbed[i - 1] == 0)
        rightEmpty := (i == length - 1 || flowerbed[i + 1] == 0)
        if flowerbed[i] == 0 && leftEmpty && rightEmpty {
            flowerbed[i] = 1
            count++
            if count >= n {
                return true
            }
        }
    }
    return count >= n
}
func main() {

}