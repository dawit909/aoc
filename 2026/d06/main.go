package main

import (
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	raw, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	input := strings.Fields(string(raw))
	grid := map[int][]int{}
	for i := range input {
		splitByDash := strings.Split(input[i], "-")
		towersConnected := strings.Split(splitByDash[1], ",")
		id, _ := strconv.Atoi(splitByDash[0])
		for _, j := range towersConnected {
			idOfConnected, _ := strconv.Atoi(j)
			grid[id] = append(grid[id], idOfConnected)
			grid[idOfConnected] = append(grid[idOfConnected], id)
		}
	}

	// 1. Find corner nodes
	corners := []int{}
	for k, v := range grid {
		if len(v) == 2 {
			corners = append(corners, k)
		}
	}

	// 2. Find the min steps from one corner to another
	minEdges := int(math.Sqrt(float64(len(grid)))) - 1

	// 3. Find a point that reaches all corner nodes by the min steps
	var isCenter bool
	for id := range grid {
		if slices.Index(corners, id) != -1 {
			continue
		}
		isCenter = true
		for _, c := range corners {
			if findMinEdges(id, c, minEdges, grid) != minEdges {
				isCenter = false
				break
			}
		}
		if isCenter {
			fmt.Println("center:", id) // part1
		}
	}

	// part2
	for _, c := range corners {
		fmt.Println(c, findMinEdges(c, 1, 9999, grid))
	}
	fmt.Println("-----")
	for _, c := range corners {
		fmt.Println(c, findMinEdges(c, 2, 9999, grid))
	}
	fmt.Println("-----")
	for _, c := range corners {
		fmt.Println(c, findMinEdges(c, 3, 9999, grid))
	}
	fmt.Println("-----")
	for _, c := range corners {
		fmt.Println(c, findMinEdges(c, 2026, 9999, grid))
	}
}

func findMinEdges(start, dst, maxEdges int, grid map[int][]int) int {
	visited := map[int]bool{start: true}
	frontier := grid[start]
	next := []int{}
	minEdges := 0
	arrived := false
	for len(frontier) > 0 && !arrived && minEdges < maxEdges {
		minEdges++
		next = []int{}
		for _, id := range frontier {
			if visited[id] {
				continue
			}
			if id == dst {
				arrived = true
				break
			}
			visited[id] = true
			next = append(next, grid[id]...)
		}
		frontier = next
	}
	return minEdges
}
