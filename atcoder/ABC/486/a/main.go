package main

import "fmt"

func main() {
	var n int
	var s string
	fmt.Scan(&n, &s)

	for i := range n {
		if s[i] == 'A' {
			fmt.Print("Alpha ")
		} else if s[i] == 'B' {
			fmt.Print("Bravo ")
		} else if s[i] == 'C' {
			fmt.Print("Charlie ")
		}
	}
}
