package main

import "fmt"

func main() {
	var s string
	fmt.Scan(&s)

	var t string
	t = t + string(s[0])
	for i := range len(s) {
		flag := true
		for j := range len(t) {
			if s[i] == t[j] {
				flag = false
				break
			}
		}
		if flag {
			t = t + string(s[i])
		}
	}
	fmt.Println(t)
}
