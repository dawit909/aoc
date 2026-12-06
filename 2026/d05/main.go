package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	funcs := parseButtons(string(data))
	fmt.Println(solve(funcs, 3, 0))     // part1
	fmt.Println(solve(funcs, -1, 9999)) // part2
}

func solve(funcs []func(int) int, maxPresses, maxVal int) int {
	visited := map[int]bool{0: true}
	frontier := []int{0}

	for step := 0; len(frontier) > 0 && (maxPresses < 0 || step < maxPresses); step++ {
		var next []int
		for _, val := range frontier {
			for _, f := range funcs {
				calc := f(val)
				if maxVal > 0 && calc > maxVal {
					continue
				}
				if !visited[calc] {
					visited[calc] = true
					next = append(next, calc)
				}
			}
		}
		frontier = next
	}

	sum := 0
	for k := range visited {
		sum += k
	}
	return sum
}

func parseButtons(input string) []func(int) int {
	var funcs []func(int) int
	for _, token := range strings.Fields(input) {
		b := strings.Trim(token, "[]")
		switch {
		case b == "oct":
			funcs = append(funcs, func(n int) int {
				v, _ := strconv.Atoi(strconv.FormatInt(int64(n), 8))
				return v
			})
		case b == "bksp":
			funcs = append(funcs, func(n int) int { return n / 10 })
		case strings.HasPrefix(b, "*"):
			a, _ := strconv.Atoi(b[1:])
			funcs = append(funcs, func(n int) int { return n * a })
		case strings.HasPrefix(b, "/"):
			a, _ := strconv.Atoi(b[1:])
			funcs = append(funcs, func(n int) int { return n / a })
		case strings.Contains(b, "->"):
			oldStr, newStr, _ := strings.Cut(b, "->")
			funcs = append(funcs, func(n int) int {
				v, _ := strconv.Atoi(strings.ReplaceAll(strconv.Itoa(n), oldStr, newStr))
				return v
			})
		default:
			a, _ := strconv.Atoi(b)
			mult := 10
			for x := a; x >= 10; x /= 10 {
				mult *= 10
			}
			funcs = append(funcs, func(n int) int { return n*mult + a })
		}
	}
	return funcs
}
