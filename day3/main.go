package main

import (
	"fmt"
	"os"
	"strings"
	"time"
)

func hasTree(grid []string, x int, y int) (hasTree bool) {
	if y >= (len(grid)-1) || y < 0 {
		return false
	}

	if x >= (len(grid[0])) || x < 0 {
		return false
	}

	return (grid[y][x] == '#')
}

func isTopLine(grid []string, x1 int, y1 int, x2 int, y2 int) (hasTopLeft bool) {
	if x1 >= x2 {
		return false
	}

	topLineXGap := (x2 - x1)
	topLineYGap := (y2 - y1)

	x3, y3 := x1 - topLineYGap, y1 + topLineXGap
	x4, y4 := x3 + topLineXGap, y3 + topLineYGap

	fmt.Printf("(%d, %d), (%d, %d), (%d, %d), (%d, %d)\n", x1, y1, x2, y2, x3, y3, x4, y4)

	if hasTree(grid, x3, y3) && hasTree(grid, x4, y4) {
		fmt.Println(x1, y1, x4, y4)
	}

	return hasTree(grid, x3, y3) && hasTree(grid, x4, y4)
}

func numSquaresWithTopRight(grid []string, trees [][2]int, x2 int, y2 int) (numSquares int) {
	numSquares = 0
	for _, tree := range trees {
		x1 := tree[0]
		y1 := tree[1]

		if isTopLine(grid, x1, y1, x2, y2) {
			numSquares++
		}
	}

	return numSquares
}

func main() {
	// Parse string input
	b, err := os.ReadFile("./input")
	if err != nil {
		fmt.Println(err)
		return
	}
	str := string(b)
	grid := strings.Split(str, "\n")

	numSquares := 0
	trees := [][2]int{}

	for y := 0; y < len(grid)-1; y++ {
		for x := 0; x < len(grid[y]); x++ {
			if hasTree(grid, x, y) {
				numSquares += numSquaresWithTopRight(grid, trees, x, y)

				trees = append(trees, [2]int{x, y})
			}
		}
	}

	fmt.Println(numSquares)
}
