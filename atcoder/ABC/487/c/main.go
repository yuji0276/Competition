package main

import "fmt"

func main() {
	var n int
	fmt.Scan(&n)

	grid := make([][]int, n)
	for i := range n {
		grid[i] = make([]int, n)
	}
	for i := range n {
		for j := range n {
			var a int
			fmt.Scan(&a)
			grid[i][j] = a
		}
	}

	count := 0
	for i := range n {
		for j := range n {
			target := grid[0][0]
		}
	}
}
