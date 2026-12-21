package main

import "fmt"

func main() {
	var n, m int
	fmt.Scan(&n, &m)

	seen := make(map[[2]int]struct{})
	for range m {
		var a, b int
		fmt.Scan(&a, &b)
		if a > b {
			a, b = b, a
		}
		seen[[2]int{a, b}] = struct{}{}
	}
	fmt.Println(len(seen))
}
