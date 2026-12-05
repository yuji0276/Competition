package main

import "fmt"

func main() {
	var a, b float64
	fmt.Scan(&a, &b)

	if a*2.54 > b {
		fmt.Println("A")
	} else {
		fmt.Println("B")
	}
}
