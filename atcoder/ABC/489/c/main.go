package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"sort"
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

	slices.Sort(reserveStart)
	slices.Sort(reserveEnd)

	for i := range q {
		count := 0
		count += sort.SearchInts(reserveEnd, queriesStart[i]+1)
		count += n - sort.SearchInts(reserveStart, queriesEnd[i])
		fmt.Fprintln(writer, count)
	}
}
