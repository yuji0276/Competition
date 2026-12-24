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
	var n, m int
	fmt.Fscan(in, &n, &m)

	first := make([]int, n)
	secondChoices := make([][]int, n)
	for range m {
		var a, b int
		fmt.Fscan(in, &a, &b)
		first[a-1]++
		secondChoices[a-1] = append(secondChoices[a-1], b-1)
	}

	maxIdx := 0
	for i := range n {
		if first[maxIdx] < first[i] {
			maxIdx = i
		}
	}

	secondIdx := -1
	for i := range n {
		if i == maxIdx {
			continue
		}
		if secondIdx == -1 || first[secondIdx] < first[i] {
			secondIdx = i
		}
	}

	for i := range n {
		best := maxIdx
		if maxIdx == i {
			best = secondIdx
		}
		for _, b := range secondChoices[i] {
			first[b]++
			if first[b] > first[best] || (first[b] == first[best] && b < best) {
				best = b
			}
		}
		fmt.Fprintln(out, best+1)
		for _, b := range secondChoices[i] {
			first[b]--
		}
	}
}
