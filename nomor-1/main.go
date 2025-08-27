package main

import (
	"fmt"
	"math"
)

func factorial(n int) int {
	if n <= 1 {
		return 1
	}

	result := 1
	for i := 2; i <= n; i++ {
		result *= i
	}

	return result
}

func f(n int) int {
	// hitung n!
	fact := factorial(n)

	// hitung 2^n
	twoPowN := 1

	for range n {
		twoPowN *= 2
	}

	val := float64(fact) / float64(twoPowN)
	return int(math.Ceil(val))
}

func main() {
	for i := 0; i <= 10; i++ {
		fmt.Printf("f(%d) = %d\n", i, f(i))
	}
}
