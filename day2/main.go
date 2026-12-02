package main

import (
	"fmt"
	"os"
)

// Returns the size of the step that the robot should take, given current position pos and destination color destColor
func nextStepSize(pos int, destColor int) (stepSize int) {
	startColor := pos % 6

	if startColor < destColor  {
		return destColor - startColor
	} else {
		return destColor - startColor + 6
	}
}

func encodeColor(c byte) (i int) {
	encoding := map[byte]int {
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}

	return encoding[c]
}

func longestPossibleStep(pos int, remainingInstructions []int) (color int) {
	startColor := pos % 6

	if remainingInstructions[startColor] > 0 {
		remainingInstructions[startColor] --
		return 6
	}

	for i := 5; i > 0; i-- {
		if remainingInstructions[(startColor + i) % 6] > 0 {
			return i
		}
	}

	return 0
}

func main() {
	b, err := os.ReadFile("./input")
	if err != nil {
		fmt.Println(err)
		return
	}

	instructions := string(b)
	instructions = instructions[0: len(instructions) - 1]

	pos := 0

	// Part 1
	for i := 0; i < len(instructions); i++ {
		pos += nextStepSize(pos, encodeColor(instructions[i]))
	}

	fmt.Println(pos)

	// Part 2
	remainingInstructions := []int{0, 0, 0, 0, 0, 0}
	for i := 0; i < len(instructions); i++ {
		remainingInstructions[encodeColor(instructions[i])] ++
	}

	pos = 0
	for i := 0; i < len(instructions); i++ {
		pos += longestPossibleStep(pos, remainingInstructions)
	}

	fmt.Println(pos)
}
