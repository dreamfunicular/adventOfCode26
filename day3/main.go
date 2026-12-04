package main

import (
	"fmt"
	"os"
	"strings"
)

func hasTree(grid []string, x int, y int) (hasTree bool) {
	if y >= (len(grid) - 1) {
		return false
	}

	if x >= (len(grid[0])) {
		return false
	}


	return (grid[y][x] == '#')
}

func isTopLine(grid []string, x1 int, y1 int, x2 int, y2 int) (hasTopLeft bool) {
	gap := (x2 - x1)

	x3, y3 := x1, y1 + gap
	x4, y4 := x2, y2 + gap

	return hasTree(grid, x3, y3) && hasTree(grid, x4, y4)
}

func numSquaresWithTopRight(grid []string, candidateTopLefts []int, x int, y int) (numSquares int) {
	for _, x1 := range candidateTopLefts {
		if isTopLine(grid, x1, y, x, y) {
			numSquares ++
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
	for y := 0; y < len(grid) - 1; y++ {

		candidateTopLefts := []int{}

		for x := 0; x < len(grid[y]); x++ {
			if hasTree(grid, x, y) {
				numSquares += numSquaresWithTopRight(grid, candidateTopLefts, x, y)
				
				candidateTopLefts = append(candidateTopLefts, x)
			}
		}
	}

	fmt.Println(numSquares)
}
