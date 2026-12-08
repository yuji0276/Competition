package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	var n int
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	fmt.Fscan(in, &n)

	colors := make([]int, n)
	for i := range n {
		var c int
		fmt.Fscan(in, &c)
		colors[i] = c
	}

	minLeft := make([]int, n)
	minRight := make([]int, n)
	const INF = 1 << 30

	for i := n - 1; i >= 0; i-- {
		if i == n-1 {
			minRight[i] = INF
		} else if colors[i] != colors[i+1] {
			minRight[i] = 1
		} else {
			minRight[i] = minRight[i+1] + 1
		}
	}

	for i := 0; i < n; i++ {
		if i == 0 {
			minLeft[i] = INF
		} else if colors[i] != colors[i-1] {
			minLeft[i] = 1
		} else {
			minLeft[i] = minLeft[i-1] + 1
		}
	}

	for i := range n {
		fmt.Fprintf(out, "%v ", min(minLeft[i], minRight[i]))
	}
}
