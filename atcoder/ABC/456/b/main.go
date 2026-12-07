package main

import "fmt"

func main() {
	daice1 := make([]int, 6)
	daice2 := make([]int, 6)
	daice3 := make([]int, 6)
	for i := range 6 {
		var a int
		fmt.Scan(&a)
		daice1[i] = a
	}
	for i := range 6 {
		var a int
		fmt.Scan(&a)
		daice2[i] = a
	}
	for i := range 6 {
		var a int
		fmt.Scan(&a)
		daice3[i] = a
	}
	opts := [6][3]int{
		{4, 5, 6},
		{4, 6, 5},
		{5, 4, 6},
		{5, 6, 4},
		{6, 4, 5},
		{6, 5, 4},
	}

	count := 0
	for i := range len(opts) {
		count1 := 0
		count2 := 0
		count3 := 0
		for j := range len(daice1) {
			if daice1[j] == opts[i][0] {
				count1++
			}
			if daice2[j] == opts[i][1] {
				count2++
			}
			if daice3[j] == opts[i][2] {
				count3++
			}
		}
		count += count1 * count2 * count3
	}
	fmt.Println(float64(count) / 216)
}
