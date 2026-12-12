package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

type route struct {
	candidates []rune
	x          int
	y          int
	prevX      int
	prevY      int
	wasDot     bool
}

func main() {
	raw, _ := os.ReadFile("input2.txt")
	input := strings.Fields(string(raw))
	runes := guess1(input)
	// fmt.Println(calculateCost(runes)) //part1

	for _, line := range runes {
		fmt.Println(string(line))
	}
	fmt.Println()
	fmt.Println()

	guess3(runes)
	fmt.Println("guess3 done")

	// runes = guess2(runes)
	printRunes(runes)
	fmt.Println()

	// coord, prevC, ok := checkDown(4, 0, runes)
	// if ok {
	// 	fmt.Println(coord, prevC)
	// } else {
	// 	fmt.Println("not ok")
	// }

	// calculateCost(runes) //part2
}

func guess2(runes [][]rune) [][]rune {
	stack := []route{}
	width := len(runes[0])
	height := len(runes)
	visited := map[[2]int]bool{}

	isInRunes := func(x, y, horizontal, vertical int) bool {
		return !(horizontal == -1 && x == 0) &&
			!(horizontal == 1 && x == width-1) &&
			!(vertical == -1 && y == 0) &&
			!(vertical == 1 && y == height-1)
	}
	isDot := func(x, y, horizontal, vertical int) bool {
		if !isInRunes(x, y, horizontal, vertical) {
			return false
		}
		return runes[y+vertical][x+horizontal] == '.'
	}
	isViable := func(x, y, horizontal, vertical int, isDotViable bool) bool {
		if !isInRunes(x, y, horizontal, vertical) {
			return false
		}
		target := runes[y+vertical][x+horizontal]
		if isDotViable && target == '.' {
			return true
		}
		if horizontal == -1 {
			return target == 'F' || target == 'L' || target == '-'
		}
		if horizontal == 1 {
			return target == 'J' || target == '7' || target == '-'
		}
		if vertical == -1 {
			return target == 'F' || target == '7' || target == '|'
		}
		return target == 'J' || target == 'L' || target == '|'
	}
	isThereDot := func() bool {
		for _, r := range runes {
			if slices.Contains(r, '.') {
				return true
			}
		}
		return false
	}

	figureOutCandidates := func(x, y int) []rune {
		candidates := []rune{}
		up, down, left, right := isViable(x, y, 0, -1, false), isViable(x, y, 0, 1, false), isViable(x, y, -1, 0, false), isViable(x, y, 1, 0, false)
		if up && down {
			return []rune{'|'}
		} else if up && left {
			return []rune{'J'}
		} else if up && right {
			return []rune{'L'}
		} else if down && left {
			return []rune{'7'}
		} else if down && right {
			return []rune{'F'}
		} else if left && right {
			return []rune{'-'}
		}
		if up {
			if isDot(x, y, 0, 1) {
				candidates = append(candidates, '|')
			}
			if isDot(x, y, -1, 0) {
				candidates = append(candidates, 'J')
			}
			if isDot(x, y, 1, 0) {
				candidates = append(candidates, 'L')
			}
		} else if down {
			if isDot(x, y, 0, -1) {
				candidates = append(candidates, '|')
			}
			if isDot(x, y, -1, 0) {
				candidates = append(candidates, '7')
			}
			if isDot(x, y, 1, 0) {
				candidates = append(candidates, 'F')
			}
		} else if left {
			if isDot(x, y, 1, 0) {
				candidates = append(candidates, '-')
			}
			if isDot(x, y, 0, 1) {
				candidates = append(candidates, '7')
			}
			if isDot(x, y, 0, -1) {
				candidates = append(candidates, 'J')
			}
		} else if right {
			if isDot(x, y, -1, 0) {
				candidates = append(candidates, '-')
			}
			if isDot(x, y, 0, 1) {
				candidates = append(candidates, 'F')
			}
			if isDot(x, y, 0, -1) {
				candidates = append(candidates, 'L')
			}
		}

		return candidates
	}
	// assume c is not a dot
	findNextRoute := func(c route) (int, int) {
		if char := runes[c.y][c.x]; char == '7' {
			if c.prevX < c.x {
				return c.x, c.y + 1
			}
			return c.x - 1, c.y
		} else if char == 'J' {
			if c.prevX < c.x {
				return c.x, c.y - 1
			}
			return c.x - 1, c.y
		} else if char == 'F' {
			if c.prevX > c.x {
				return c.x, c.y + 1
			}
			return c.x + 1, c.y
		} else if char == 'L' {
			if c.prevX > c.x {
				return c.x, c.y - 1
			}
			return c.x + 1, c.y
		} else if char == '|' {
			if c.prevY < c.y {
				return c.x, c.y + 1
			}
			return c.x, c.y - 1
		} else { // char == '-'
			if c.prevX < c.x {
				return c.x + 1, c.y
			}
			return c.x - 1, c.y
		}
	}
	findLenOfRoutes := func(x, y int, isDotViable bool) int {
		cnt := 0
		bools := []bool{isViable(x, y, 0, -1, isDotViable), isViable(x, y, 0, 1, isDotViable), isViable(x, y, -1, 0, isDotViable), isViable(x, y, 1, 0, isDotViable)}
		for _, b := range bools {
			if b {
				cnt++
			}
		}
		return cnt
	}
	findInitialDot := func() route {
		for y, line := range runes {
			for x := range line {
				if runes[y][x] == '.' {
					if routesLen := findLenOfRoutes(x, y, false); routesLen != 1 && routesLen != 2 {
						continue
					}
					candidates := figureOutCandidates(x, y)
					if len(candidates) == 0 {
						continue
					}
					prevX, prevY := x, y
					if isViable(x, y, -1, 0, false) {
						prevX -= 1
					} else if isViable(x, y, 1, 0, false) {
						prevX += 1
					} else if isViable(x, y, 0, -1, false) {
						prevY -= 1
					} else {
						prevY += 1
					}
					return route{
						x: x, y: y, prevX: prevX, prevY: prevY, wasDot: true, candidates: candidates,
					}
				}
			}
		}
		return route{x: -1, y: -1}
	}
	printRunes := func(last route) {
		temp := runes[last.y][last.x]
		runes[last.y][last.x] = '*'
		for _, line := range runes {
			fmt.Println(string(line))
		}
		runes[last.y][last.x] = temp
		fmt.Println()
	}
	rollBack := func(print bool) {
		if print {
			fmt.Println("before:")
			printRunes(stack[len(stack)-1])
		}

		found := false
		for i := len(stack) - 1; i > -1; i-- {
			if stack[i].wasDot {
				runes[stack[i].y][stack[i].x] = '.'
				if len(stack[i].candidates) > 0 {
					stack = slices.Delete(stack, i+1, len(stack))
					found = true
					break
				}
			}
		}
		if !found {
			panic("can't roll back")
		}
		visited = map[[2]int]bool{}
		for _, c := range stack {
			visited[[2]int{c.x, c.y}] = true
		}
		if print {
			fmt.Println("after:")
			printRunes(stack[len(stack)-1])
			fmt.Println()
		}

	}

	isThereALoop := func() bool {

		startX, startY := stack[0].x, stack[0].y

		x, y := findNextRoute(stack[0])
		rt := route{x: x, y: y, prevX: stack[0].x, prevY: stack[0].y}

		for cnt := 0; cnt <= width*height; cnt++ {
			x, y = rt.x, rt.y
			if x == startX && y == startY {
				return true
			}
			x, y = findNextRoute(rt)
			if target := runes[y][x]; target == '#' || target == '.' {
				return false
			}
			rt = route{x: x, y: y, prevX: rt.x, prevY: rt.y}
		}
		return false
	}

	initDot := findInitialDot()

	if initDot.x == -1 {
		panic("something wrong")
	}
	stack = append(stack, initDot)
	for true {
		last := stack[len(stack)-1]
		if !isThereDot() {
			if !isThereALoop() {
				// fmt.Println("rollback: no dot and no loop")
				rollBack(false)
				continue
			}
		}

		if last.wasDot && len(last.candidates) == 0 {
			// fmt.Println("rolled back: last.wasDot && len(last.candidates) == 0")
			rollBack(false)
			continue
		}
		if last.wasDot {
			runes[last.y][last.x] = last.candidates[0]
			stack[len(stack)-1].candidates = slices.Delete(stack[len(stack)-1].candidates, 0, 1)
		}

		nextX, nextY := findNextRoute(last)
		if !isViable(last.x, last.y, nextX-last.x, nextY-last.y, true) {
			// fmt.Println("rolled back: !isViable(...)")
			rollBack(false)
			continue
		}

		if visited[[2]int{nextX, nextY}] {
			if isThereALoop() && !isThereDot() {
				break
			}
			// fmt.Println("visited[[2]int{nextX, nextY}]")
			rollBack(false)
			continue

		}

		visited[[2]int{last.x, last.y}] = true
		wasDot := runes[nextY][nextX] == '.'
		next := route{x: nextX, y: nextY, prevX: last.x, prevY: last.y, wasDot: wasDot}

		if wasDot {
			next.candidates = figureOutCandidates(nextX, nextY)
		}
		stack = append(stack, next)
	}
	printRunes(stack[len(stack)-1])
	return runes
}

func calculateCost(runes [][]rune) int {
	costRef := map[rune]int{'|': 2, '-': 3, 'F': 5, '7': 7, 'L': 11, 'J': 13}
	time := 0
	for row, line := range runes {
		for col, char := range line {
			if char == '.' || char == '#' {
				continue
			}
			factor := row + 1 + col*1000
			time += factor * costRef[char]
		}
	}

	return time
}

func guess1(input []string) [][]rune {
	runes := [][]rune{}
	for _, v := range input {
		runes = append(runes, []rune(v))
	}
	if runes[0][0] == '.' {
		runes[0][0] = 'F'
	}
	width := len(runes[0])
	height := len(runes)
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
		for row, line := range runes {
			for col, char := range line {
				if char != '.' {
					continue
				}
				up := false
				down := false
				left := false
				right := false
				cnt := 0
				if row > 0 {
					if neighbor := runes[row-1][col]; neighbor == '7' || neighbor == 'F' || neighbor == '|' {
						up = true
						cnt++
					}
				}
				if row < height-1 {
					if neighbor := runes[row+1][col]; neighbor == 'L' || neighbor == 'J' || neighbor == '|' {
						down = true
						cnt++
					}
				}
				if col > 0 {
					if neighbor := runes[row][col-1]; neighbor == 'L' || neighbor == 'F' || neighbor == '-' {
						left = true
						cnt++
					}
				}
				if col < width-1 {
					if neighbor := runes[row][col+1]; neighbor == 'J' || neighbor == '7' || neighbor == '-' {
						right = true
						cnt++
					}
				}

				if cnt > 2 {
					continue
				}

				if cnt < 2 {
					if row > 0 {
						if neighbor := runes[row-1][col]; neighbor == '.' {
							up = true
							cnt++
						}
					}
					if row < height-1 {
						if neighbor := runes[row+1][col]; neighbor == '.' {
							down = true
							cnt++
						}
					}
					if col > 0 {
						if neighbor := runes[row][col-1]; neighbor == '.' {
							left = true
							cnt++
						}
					}
					if col < width-1 {
						if neighbor := runes[row][col+1]; neighbor == '.' {
							right = true
							cnt++
						}
					}
				}

				if cnt != 2 {
					continue
				}

				changed = true
				if up && down {
					runes[row][col] = '|'
				} else if left && right {
					runes[row][col] = '-'
				} else if up {
					if left {
						runes[row][col] = 'J'
					} else {
						runes[row][col] = 'L'
					}
				} else if down {
					if left {
						runes[row][col] = '7'
					} else {
						runes[row][col] = 'F'
					}
				}
			}
		}
	}
	return runes
}

func printRunes(runes [][]rune) {
	for _, line := range runes {
		fmt.Println(string(line))
	}
	fmt.Println()
}
