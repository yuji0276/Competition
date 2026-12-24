package main

import "fmt"

func main() {
	var s, t, u string
	fmt.Scan(&s, &t, &u)

	if ((s[0] == u[0]) || (s[1] == u[0])) && ((t[0] == u[1]) || (t[1] == u[1])) {
		fmt.Println("Yes")
	} else {
		fmt.Println("No")
	}
}
