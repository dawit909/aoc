package main

import (
	"fmt"
	"strings"
)

var sth string = "roygbv"

func part1(input string) {
	prev := 'r'
	steps := 0
	for _, i := range input {
		steps += calculateSteps(i, prev)
		prev = i
	}
	fmt.Println(steps)
}

func part2(input string) {
	// 1. initalization
	steps := 0
	prev := 'r'
	maxLetterCnts := map[rune]int{}

	for j := 0; j < 30; j++ {
		// 2. find next largest letter
		checkedOutLetters := map[rune]bool{}
		maxSteps := -1
		maxLetter := rune(0)
		maxLetterCnt := 0
		for _, i := range input {
			if maxLetterCnts[i] > 0 {
				continue
			}
			if i == maxLetter {
				maxLetterCnt++
			}
			if checkedOutLetters[i] {
				continue
			}
			// found the next max
			if tempSteps := calculateSteps(i, prev); tempSteps > maxSteps {
				maxSteps = tempSteps
				maxLetter = i
				maxLetterCnt = 1
			}
			checkedOutLetters[i] = true
		}

		if maxSteps == -1 {
			break
		}

		// 3. calculate steps
		maxLetterCnts[maxLetter] = maxLetterCnt
		steps += calculateSteps(maxLetter, prev) + 6*(maxLetterCnt-1)
		prev = maxLetter
	}
	fmt.Println(steps)
}

func main() {
	var input string = "ygrvvrygry..."
	part2(input)
}

func calculateSteps(input, prev rune) int {
	if input == prev {
		return 6
	}
	temp := strings.Index(sth, string(input)) - strings.Index(sth, string(prev))
	steps := (temp%6 + 6) % 6

	return steps
}
