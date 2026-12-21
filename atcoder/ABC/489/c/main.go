package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	writer := bufio.NewWriter(os.Stdout)
	defer writer.Flush()
	var n, q int
	fmt.Fscan(reader, &n, &q)

	reserveStart := make([]int, n)
	reserveEnd := make([]int, n)
	for i := range n {
		var l, r int
		fmt.Fscan(reader, &l, &r)
		reserveStart[i] = l
		reserveEnd[i] = r
	}

	queriesStart := make([]int, q)
	queriesEnd := make([]int, q)
	for i := range q {
		var s, e int
		fmt.Fscan(reader, &s, &e)
		queriesStart[i] = s
		queriesEnd[i] = e
	}

	for i := range q {
		count := 0
		for j := range n {
			if (queriesStart[i] >= reserveEnd[j]) || (queriesEnd[i] <= reserveStart[j]) {
				count++
			}
		}
		fmt.Fprintln(writer, count)
	}
}
