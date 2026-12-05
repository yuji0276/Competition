package main

import (
	"fmt"
	"strings"
)

func main() {
	slice := make([]string, 3)

	for i := range 3 {
		var s string
		fmt.Scan(&s)
		slice[i] = s
	}

	var t string
	fmt.Scan(&t)

	var sb strings.Builder

	for i := 0; i < len(t); i++ {
		idx := int(t[i]) - '1'
		sb.WriteString(slice[idx])
	}
	result := sb.String()

	fmt.Println(result)
}
