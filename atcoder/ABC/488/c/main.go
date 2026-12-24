package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	var n int
	var s string
	fmt.Fscan(in, &n, &s)

	k := 0
	for i := range n {
		if s[i] == '1' {
			k++
		}
	}

	count := 0
	for i := range k {
		if s[i] == '0' {
			count++
		}
	}
	min := count

	for i := k; i < n; i++ {
		if s[i] == '0' {
			count++
		}
		if s[i-k] == '0' {
			count--
		}
		if count < min {
			min = count
		}
	}
	fmt.Fprintln(out, min)
}
