package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	input, _ := os.ReadFile("input.txt")
	barcodes1 := strings.Split(string(input), "\n")
	barcodes2 := []string{strings.Join(strings.Split(string(input), "\n"), "")}

	part1 := 0
	part2 := 0
	for _, b := range barcodes1 {
		cost1 := 1
		for ; cost1 <= len(b); cost1++ {
			if test(b, cost1) {
				part1 += cost1
				break
			}
		}
	}

	for _, b := range barcodes2 {
		cost2 := 1
		for ; cost2 <= len(b); cost2++ {
			if test(b, cost2) {
				part2 += cost2
				break
			}
		}
	}
	fmt.Println(part1)
	fmt.Println(part2)
}

func test(b string, cost int) bool {
	guess := make([]rune, cost)
	for i := range guess {
		guess[i] = '?'
	}
	for i := range b {
		if i%cost == 0 {
			for j := 0; j < cost && i+j < len(b); j++ {
				if guess[j] != rune(b[i+j]) {
					if guess[j] == '?' {
						guess[j] = rune(b[i+j])
					} else if rune(b[i+j]) == '?' {
						continue
					} else {
						return false
					}
				}
			}
		}
	}
	return true
}
