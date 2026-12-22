package main

import (
	"bufio"
	"fmt"
	"os"
)

type point struct{ i, j int }

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	var n int
	fmt.Fscan(in, &n)

	melonpan := make([][]int, n)
	dist := make([][]int, n)
	for i := range n {
		melonpan[i] = make([]int, n)
		dist[i] = make([]int, n)
		for j := range n {
			fmt.Fscan(in, &melonpan[i][j])
			dist[i][j] = -1
		}
	}

	dirs := []point{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

	dist[0][0] = 1
	queue := []point{{0, 0}}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		now := dist[cur.i][cur.j]

		for _, d := range dirs {
			ni, nj := cur.i+d.i, cur.j+d.j

			if ni < 0 || ni >= n || nj < 0 || nj >= n {
				continue
			}
			if dist[ni][nj] != -1 {
				continue
			}
			if now%2 == 1 && melonpan[ni][nj] >= melonpan[cur.i][cur.j] {
				continue
			}
			if now%2 == 0 && melonpan[ni][nj] <= melonpan[cur.i][cur.j] {
				continue
			}

			dist[ni][nj] = now + 1
			queue = append(queue, point{ni, nj})
		}
	}

	fmt.Fprintln(out, dist[n-1][n-1])
}
