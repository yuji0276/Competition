package main

import (
	"fmt"
	"sort"
)

func main() {
	var n, m int
	fmt.Scan(&n, &m)
	players := make([]int, n)
	for i := range n {
		var a int
		fmt.Scan(&a)
		players[i] = a
	}

	for range m {
		var x, y int
		fmt.Scan(&x, &y)
		for j := range n {
			if players[j] == x {
				players[j] = y
			}
		}
	}
	sort.Ints(players)
	for i := range n {
		fmt.Printf("%v ", players[i])
	}
}
