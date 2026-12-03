package main

import "fmt"

func main() {
	x := fact(5)
	fmt.Printf("hello %d", x) // Your code here
}
func fact(num int) int {
	if num == 1 {
		return 1
	}
	return num * fact(num-1)
}
