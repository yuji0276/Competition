package main

import "fmt"

func main() {
	var a, b float64
	fmt.Scan(&a, &b)

	var satistied float64
	satistied = 0

	i := 1
	for a > 0.01 {
		satistied += a
		a /= 2
		if satistied >= b {
			break
		}
		i++
	}
	if satistied >= b {
		fmt.Println(i)
	} else {
		fmt.Println("-1")
	}
}
