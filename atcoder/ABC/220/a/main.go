package main

import "fmt"

func main() {
	var a, b, c int
	fmt.Scan(&a, &b, &c)

	i := 1
	for {
		target := c * i
		i++
		if (a <= target) && (target <= b) {
			fmt.Println(target)
			break
		}
		if b <= target {
			fmt.Println("-1")
			break
		}
	}
}
