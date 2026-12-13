package dp

var Count int = 0

func FibMemo(n int, memo map[int]int) int {
	Count++
	if n <= 1 {
		return n
	}
	if val, exists := memo[n]; exists {
		return val
	}
	memo[n] = FibMemo(n-1, memo) + FibMemo(n-2, memo)
	return memo[n]
}
func FibRec(n int, memo map[int]int) int {
	Count++
	if n <= 1 {
		return n
	}
	return FibRec(n-1, memo) + FibRec(n-2, memo)

}
