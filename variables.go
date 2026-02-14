package main

import "fmt"

// fibonacci returns the nth Fibonacci number
func fibonacci(n int) int {
	if n <= 1 {
		return n
	}

	a := 0
	b := 1

	for i := 2; i <= n; i++ {
		a, b = b, a+b
	}

	return b
}

func main() {
	n := 10
	fmt.Println("Fibonacci sequence up to", n)

	for i := 0; i <= n; i++ {
		fmt.Println(fibonacci(i))
	}
}
