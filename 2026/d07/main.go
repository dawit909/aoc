package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

type someStruct struct {
	kind    string
	x       int
	y       int
	refPnt1 string
	refPnt2 string
}

func main() {
	// 1. Read input and save it into grid
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	grid := map[string]someStruct{}
	for scanner.Scan() {
		line := scanner.Text()
		split := strings.Split(line, " ")
		switch split[2] {
		case "between":
			grid[split[0]] = someStruct{
				kind:    "between",
				refPnt1: split[3],
				refPnt2: split[5],
			}
		case "at":
			coords := strings.Split(split[3], ",")
			x, err := strconv.Atoi(coords[0])
			if err != nil {
				panic(err)
			}
			y, err := strconv.Atoi(coords[1])
			if err != nil {
				panic(err)
			}
			grid[split[0]] = someStruct{
				kind: "at",
				x:    x,
				y:    y,
			}

		default: // "from"
			coords := strings.Split(split[2], ",")
			x, err := strconv.Atoi(coords[0])
			if err != nil {
				panic(err)
			}
			y, err := strconv.Atoi(coords[1])
			if err != nil {
				panic(err)
			}
			grid[split[0]] = someStruct{
				kind:    "from",
				x:       x,
				y:       y,
				refPnt1: split[4],
			}
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	// 2. Convert the kind of sub-locations into "at" until all of them are of "at" through a stack
	stack := []string{"SHOVEL"}
	for len(stack) > 0 {
		i := len(stack) - 1
		target := stack[i]

		switch grid[target].kind {
		case "at":
		case "between":
			if grid[grid[target].refPnt1].kind != "at" {
				stack = append(stack, grid[target].refPnt1)
			}
			if grid[grid[target].refPnt2].kind != "at" {
				stack = append(stack, grid[target].refPnt2)
			}
			if grid[grid[target].refPnt1].kind == "at" && grid[grid[target].refPnt2].kind == "at" {
				if entry, ok := grid[target]; ok {
					x := (grid[grid[target].refPnt1].x + grid[grid[target].refPnt2].x) / 2
					y := (grid[grid[target].refPnt1].y + grid[grid[target].refPnt2].y) / 2
					entry.kind = "at"
					entry.x = x
					entry.y = y
					grid[target] = entry
				}
				stack = slices.Delete(stack, i, i+1)
			}
		case "from":
			if grid[grid[target].refPnt1].kind != "at" {
				stack = append(stack, grid[target].refPnt1)
			} else {
				if entry, ok := grid[target]; ok {
					x := entry.x + grid[grid[target].refPnt1].x
					y := entry.y + grid[grid[target].refPnt1].y
					entry.kind = "at"
					entry.x = x
					entry.y = y
					grid[target] = entry
				}
				stack = slices.Delete(stack, i, i+1)
			}
		}
	}

	fmt.Printf("%d,%d\n", grid["SHOVEL"].x, grid["SHOVEL"].y)
}
