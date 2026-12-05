package main

import "fmt"

func main() {
	var n, k int
	var s string

	fmt.Scan(&n, &k)
	fmt.Scan(&s)

	count := 0
	for i := range n {
		if (s[i] == 'o') && ((i+k >= n) || (s[i+k] == '.')) {
			count++
		}
	}
	fmt.Println(count)
}
