package main

import (
	"bufio"
	"fmt"
	"math/bits"
	"os"
	"strings"
)

const (
	up uint8 = 1 << iota
	down
	left
	right
)

type shape struct {
	glyph rune
	dirs  uint8
}

type neighbor struct {
	cell int
	dir  uint8
}

type position struct {
	x, y int
}

var shapes = []shape{
	{'|', up | down},
	{'-', left | right},
	{'F', down | right},
	{'7', down | left},
	{'L', up | right},
	{'J', up | left},
}

var shapeForGlyph = map[rune]int{
	'|': 0,
	'-': 1,
	'F': 2,
	'7': 3,
	'L': 4,
	'J': 5,
}

var directionInfo = []struct {
	dx, dy int
	dir    uint8
	op     uint8
}{
	{0, -1, up, down},
	{0, 1, down, up},
	{-1, 0, left, right},
	{1, 0, right, left},
}

func main() {
	filename := "input.txt"
	if len(os.Args) > 1 {
		filename = os.Args[1]
	}

	grid, err := readGrid(filename)
	if err != nil {
		fmt.Fprintln(os.Stderr, "read input:", err)
		os.Exit(1)
	}

	part1 := cloneGrid(grid)
	inferObviousPipes(part1)
	fmt.Printf("Part 1: %d microseconds\n", calculateCost(part1))

	part2, err := solveSingleCircuit(grid)
	if err != nil {
		fmt.Fprintln(os.Stderr, "solve part 2:", err)
		os.Exit(1)
	}

	fmt.Println("Part 2 repaired board:")
	printGrid(part2)
	fmt.Printf("Part 2: %d microseconds\n", calculateCost(part2))
}

func readGrid(filename string) ([][]rune, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var grid [][]rune
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		grid = append(grid, []rune(line))
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(grid) == 0 {
		return nil, fmt.Errorf("input is empty")
	}
	width := len(grid[0])
	for y, row := range grid {
		if len(row) != width {
			return nil, fmt.Errorf("row %d has width %d; expected %d", y+1, len(row), width)
		}
		for x, ch := range row {
			if ch != '#' && ch != '.' {
				if _, ok := shapeForGlyph[ch]; !ok {
					return nil, fmt.Errorf("unknown tile %q at (%d,%d)", ch, x, y)
				}
			}
		}
	}
	return grid, nil
}

func cloneGrid(grid [][]rune) [][]rune {
	copyOfGrid := make([][]rune, len(grid))
	for y := range grid {
		copyOfGrid[y] = append([]rune(nil), grid[y]...)
	}
	return copyOfGrid
}

// Part 1: repeatedly fill a damaged cell when its two connections can be
// determined from the surrounding fixed/previously inferred tiles.
func inferObviousPipes(runes [][]rune) {
	if len(runes) == 0 || len(runes[0]) == 0 {
		return
	}
	height, width := len(runes), len(runes[0])
	if runes[0][0] == '.' {
		runes[0][0] = 'F'
	}
	if runes[0][width-1] == '.' {
		runes[0][width-1] = '7'
	}
	if runes[height-1][0] == '.' {
		runes[height-1][0] = 'L'
	}
	if runes[height-1][width-1] == '.' {
		runes[height-1][width-1] = 'J'
	}

	changed := true
	for changed {
		changed = false
		for y := range runes {
			for x, ch := range runes[y] {
				if ch != '.' {
					continue
				}

				var upConn, downConn, leftConn, rightConn bool
				count := 0
				if y > 0 {
					n := runes[y-1][x]
					if n == '7' || n == 'F' || n == '|' {
						upConn, count = true, count+1
					}
				}
				if y < height-1 {
					n := runes[y+1][x]
					if n == 'L' || n == 'J' || n == '|' {
						downConn, count = true, count+1
					}
				}
				if x > 0 {
					n := runes[y][x-1]
					if n == 'L' || n == 'F' || n == '-' {
						leftConn, count = true, count+1
					}
				}
				if x < width-1 {
					n := runes[y][x+1]
					if n == 'J' || n == '7' || n == '-' {
						rightConn, count = true, count+1
					}
				}
				if count > 2 {
					continue
				}

				if count < 2 {
					if y > 0 && runes[y-1][x] == '.' {
						upConn, count = true, count+1
					}
					if y < height-1 && runes[y+1][x] == '.' {
						downConn, count = true, count+1
					}
					if x > 0 && runes[y][x-1] == '.' {
						leftConn, count = true, count+1
					}
					if x < width-1 && runes[y][x+1] == '.' {
						rightConn, count = true, count+1
					}
				}
				if count != 2 {
					continue
				}

				switch {
				case upConn && downConn:
					runes[y][x] = '|'
				case leftConn && rightConn:
					runes[y][x] = '-'
				case upConn && leftConn:
					runes[y][x] = 'J'
				case upConn && rightConn:
					runes[y][x] = 'L'
				case downConn && leftConn:
					runes[y][x] = '7'
				case downConn && rightConn:
					runes[y][x] = 'F'
				default:
					continue
				}
				changed = true
			}
		}
	}
}

func calculateCost(grid [][]rune) int64 {
	baseCost := map[rune]int64{
		'|': 2,
		'-': 3,
		'F': 5,
		'7': 7,
		'L': 11,
		'J': 13,
	}
	var total int64
	for y, row := range grid {
		for x, ch := range row {
			if cost, ok := baseCost[ch]; ok {
				positionFactor := int64(y + 1 + x*1000)
				total += positionFactor * cost
			}
		}
	}
	return total
}

func printGrid(grid [][]rune) {
	for _, row := range grid {
		fmt.Println(string(row))
	}
}

// solveSingleCircuit finds an orientation for every non-obstruction cell.
// Each tile has exactly two exits, adjacent tiles must agree about whether
// their shared edge is connected, and the resulting graph must be one cycle.
func solveSingleCircuit(grid [][]rune) ([][]rune, error) {
	height, width := len(grid), len(grid[0])
	cellAt := make([][]int, height)
	positions := make([]position, 0)
	for y := 0; y < height; y++ {
		cellAt[y] = make([]int, width)
		for x := 0; x < width; x++ {
			cellAt[y][x] = -1
			if grid[y][x] != '#' {
				cellAt[y][x] = len(positions)
				positions = append(positions, position{x, y})
			}
		}
	}
	if len(positions) < 4 {
		return nil, fmt.Errorf("board has too few trace cells")
	}

	neighbors := make([][]neighbor, len(positions))
	domains := make([]uint8, len(positions))
	for i, pos := range positions {
		for _, d := range directionInfo {
			nx, ny := pos.x+d.dx, pos.y+d.dy
			if nx >= 0 && nx < width && ny >= 0 && ny < height && cellAt[ny][nx] >= 0 {
				neighbors[i] = append(neighbors[i], neighbor{cell: cellAt[ny][nx], dir: d.dir})
			}
		}

		ch := grid[pos.y][pos.x]
		if ch == '.' {
			domains[i] = (1 << len(shapes)) - 1
		} else {
			shapeIndex, ok := shapeForGlyph[ch]
			if !ok {
				return nil, fmt.Errorf("invalid tile %q at (%d,%d)", ch, pos.x, pos.y)
			}
			domains[i] = 1 << shapeIndex
		}

		// A pipe cannot point beyond the board or into an obstruction.
		for s := range shapes {
			bit := uint8(1 << s)
			if domains[i]&bit == 0 {
				continue
			}
			for _, d := range directionInfo {
				if shapes[s].dirs&d.dir != 0 && !hasNeighborInDirection(neighbors[i], d.dir) {
					domains[i] &^= bit
					break
				}
			}
		}
		if domains[i] == 0 {
			return nil, fmt.Errorf("tile at (%d,%d) has no possible orientation", pos.x, pos.y)
		}
	}

	solution, ok := searchCircuit(domains, neighbors)
	if !ok {
		return nil, fmt.Errorf("no single-circuit repair satisfies the given tiles")
	}

	result := cloneGrid(grid)
	for i, pos := range positions {
		shapeIndex := bits.TrailingZeros8(solution[i])
		result[pos.y][pos.x] = shapes[shapeIndex].glyph
	}
	return result, nil
}

func hasNeighborInDirection(neighbors []neighbor, dir uint8) bool {
	for _, n := range neighbors {
		if n.dir == dir {
			return true
		}
	}
	return false
}

func searchCircuit(domains []uint8, neighbors [][]neighbor) ([]uint8, bool) {
	if !propagateDomains(domains, neighbors) || hasPrematureCycle(domains, neighbors) {
		return nil, false
	}

	branchCell := -1
	bestSize := len(shapes) + 1
	for i, domain := range domains {
		size := bits.OnesCount8(domain)
		if size > 1 && size < bestSize {
			branchCell, bestSize = i, size
		}
	}
	if branchCell == -1 {
		if isOneCircuit(domains, neighbors) {
			return domains, true
		}
		return nil, false
	}

	for s := range shapes {
		bit := uint8(1 << s)
		if domains[branchCell]&bit == 0 {
			continue
		}
		branch := append([]uint8(nil), domains...)
		branch[branchCell] = bit
		if answer, ok := searchCircuit(branch, neighbors); ok {
			return answer, true
		}
	}
	return nil, false
}

// Arc consistency: for every shared edge, both cells must either use it or
// both leave it unused.
func propagateDomains(domains []uint8, neighbors [][]neighbor) bool {
	opposite := map[uint8]uint8{up: down, down: up, left: right, right: left}
	changed := true
	for changed {
		changed = false
		for i, adjacent := range neighbors {
			for _, n := range adjacent {
				var supported uint8
				for s := range shapes {
					sBit := uint8(1 << s)
					if domains[i]&sBit == 0 {
						continue
					}
					usesEdge := shapes[s].dirs&n.dir != 0
					for t := range shapes {
						tBit := uint8(1 << t)
						if domains[n.cell]&tBit == 0 {
							continue
						}
						neighborUsesEdge := shapes[t].dirs&opposite[n.dir] != 0
						if usesEdge == neighborUsesEdge {
							supported |= sBit
							break
						}
					}
				}
				if supported == 0 {
					return false
				}
				if supported != domains[i] {
					domains[i] = supported
					changed = true
				}
			}
		}
	}
	return true
}

// If forced edges already form a smaller closed cycle, no later choice can
// connect that cycle to the remaining cells.
func hasPrematureCycle(domains []uint8, neighbors [][]neighbor) bool {
	forced := make([][]int, len(domains))
	for i, adjacent := range neighbors {
		for _, n := range adjacent {
			if i >= n.cell {
				continue
			}
			allUseEdge := true
			for s := range shapes {
				if domains[i]&(1<<s) != 0 && shapes[s].dirs&n.dir == 0 {
					allUseEdge = false
					break
				}
			}
			if allUseEdge {
				forced[i] = append(forced[i], n.cell)
				forced[n.cell] = append(forced[n.cell], i)
			}
		}
	}

	seen := make([]bool, len(domains))
	for start := range domains {
		if seen[start] {
			continue
		}
		stack := []int{start}
		seen[start] = true
		component := 0
		allDegreeTwo := true
		for len(stack) > 0 {
			v := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			component++
			if len(forced[v]) != 2 {
				allDegreeTwo = false
			}
			for _, next := range forced[v] {
				if !seen[next] {
					seen[next] = true
					stack = append(stack, next)
				}
			}
		}
		if allDegreeTwo && component < len(domains) {
			return true
		}
	}
	return false
}

func isOneCircuit(domains []uint8, neighbors [][]neighbor) bool {
	if len(domains) == 0 {
		return false
	}
	adjacency := make([][]int, len(domains))
	for i, adjacent := range neighbors {
		shapeIndex := bits.TrailingZeros8(domains[i])
		for _, n := range adjacent {
			if shapes[shapeIndex].dirs&n.dir != 0 {
				adjacency[i] = append(adjacency[i], n.cell)
			}
		}
		if len(adjacency[i]) != 2 {
			return false
		}
	}

	seen := make([]bool, len(domains))
	stack := []int{0}
	seen[0] = true
	visited := 0
	for len(stack) > 0 {
		v := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		visited++
		for _, next := range adjacency[v] {
			if !seen[next] {
				seen[next] = true
				stack = append(stack, next)
			}
		}
	}
	return visited == len(domains)
}

// Kept for compatibility with the experimental main2.go file.
func printRunes(runes [][]rune) { printGrid(runes) }
