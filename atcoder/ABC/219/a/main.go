package main

import "fmt"

func main() {
	var x int
	fmt.Scan(&x)
	if (0 <= x) && (x < 40) {
		fmt.Println(40 - x)
	} else if (40 <= x) && (x < 70) {
		fmt.Println(70 - x)
	} else if (70 <= x) && (x < 90) {
		fmt.Println(90 - x)
	} else {
		fmt.Println("expert")
	}
}
