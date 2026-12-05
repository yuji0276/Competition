package main

import (
	"fmt"
)

func convert(a, k int) int {
	result, w := 0, 1
	for a > 0 {
		result += (a % 10) * w
		w *= k
		a /= 10
	}
	return result
}

func main() {
	var k int
	var a, b int
	fmt.Scan(&k)
	fmt.Scan(&a, &b)

	a = convert(a, k)
	b = convert(b, k)

	fmt.Println(a * b)
}
