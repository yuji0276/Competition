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
	fmt.Fscan(in, &n)

	melonpan := make([][]int, n)
	for i := range n {
		melonpan[i] = make([]int, n)
	}

	for i := range n {
		for j := range n {
			var a int
			fmt.Fscan(in, &a)
			melonpan[i][j] = a
		}
	}
}
