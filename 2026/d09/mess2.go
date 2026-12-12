package main

import (
	"fmt"
	"math"
	"slices"
)

type List struct {
	first, last *Point
}

type Coord struct {
	x, y int
}
type Point struct {
	x, y, preX, preY int
	prev, next       *Point
	candidates       []Coord
	preCoords        []Coord
	neigh            []Coord
	char             rune
}

func (l *List) getLen() int {
	if l.first == nil {
		return 0
	}
	if l.last == nil {
		return 1
	}
	cnt := 1
	p := l.first
	for ; p != l.last; p = p.next {
		cnt++
	}
	return cnt
}

func (l *List) append(p *Point) {
	if leng := l.getLen(); leng == 0 {
		l.first = p
	} else if leng == 1 {
		l.last = p
		l.first.next = p
		p.prev = l.first
	} else {
		l.last.next, p.prev = p, l.last
		l.last = p
	}
}

func (l *List) print() {
	fmt.Printf("{")
	for curr := l.first; curr != l.last; curr = curr.next {
		fmt.Printf("[x:%d, y:%d, candidates: %v]\n", curr.x, curr.y, curr.candidates)
	}
	if l.last != nil {
		fmt.Printf("[x:%d, y:%d, candidates: %v]\n", l.last.x, l.last.y, l.last.candidates)
	}
	fmt.Printf("}\n")
}

func (l *List) contains(p *Point) bool {
	start := l.first

	if start == nil || p == nil {
		return false
	}

	if start.x == p.x && start.y == p.y {
		return true
	}
	for curr := start.next; curr != start && curr != nil; curr = curr.next {
		if curr.x == p.x && curr.y == p.y {
			return true
		}
	}
	return false
}
func (l *List) rollback(runes [][]rune) *Point {
	start := l.last
	for curr := start.prev; curr != nil; curr = curr.prev {
		runes[l.last.y][l.last.x] = '.'
		if len(curr.candidates) > 0 {
			l.last = curr
			next := &Point{
				x:    curr.candidates[0].x,
				y:    curr.candidates[0].y,
				preX: curr.preCoords[0].x,
				preY: curr.preCoords[0].y,
			}
			curr.candidates = slices.Delete(curr.candidates, 0, 1)
			curr.preCoords = slices.Delete(curr.preCoords, 0, 1)
			curr.neigh = slices.Delete(curr.neigh, 0, 1)
			l.append(next)
			return l.last
		}
	}
	return nil
}

func (p *Point) setChar(c rune, runes [][]rune) {
	p.char = c
	runes[p.y][p.x] = c
}

func (p *Point) isCircular() bool {
	next := p.next
	for next != nil {
		if next.x == p.x && next.y == p.y {
			return true
		}
		next = next.next
	}
	return false
}

func guess3(runes [][]rune) [][]rune {
	l := List{}
	pnt1 := &Point{x: 4, y: 0, preX: 3, preY: 0}
	pnt1.candidates = []Coord{{5, 0}, {4, 1}}
	pnt1.preCoords = []Coord{{4, 0}, {4, 0}}
	pnt1.neigh = []Coord{{5, 0}, {4, 1}}

	pnt2 := &Point{x: pnt1.candidates[0].x,
		y:    pnt1.candidates[0].y,
		preX: pnt1.preCoords[0].x,
		preY: pnt1.preCoords[0].y,
	}
	pnt1.setChar('-', runes)
	pnt1.candidates = slices.Delete(pnt1.candidates, 0, 1)
	pnt1.preCoords = slices.Delete(pnt1.preCoords, 0, 1)
	pnt1.neigh = slices.Delete(pnt1.neigh, 0, 1)

	l.append(pnt1)
	l.append(pnt2)

	for curr := l.last; !(l.getLen() == len(runes)*len(runes[0]) && l.first.isCircular()); curr = l.last {
		if curr == nil {
			curr = l.first
		}
		if l.contains(curr.next) && l.getLen() != 1 {
			if l.getLen() == len(runes)*len(runes[0]) {
				break
			}
			fmt.Println("incomplete circular")
			l.rollback(runes)
			continue
		}

		nextFr := &Point{}
		candidates := []Coord{}
		preCoords := []Coord{}
		neigh := []Coord{}
		if left, leftPrev, ok := checkLeft(curr.x, curr.y, runes); ok {
			if !l.contains(&Point{x: left.x, y: left.y}) &&
				!slices.Contains(candidates, left) {
				candidates = append(candidates, left)
				preCoords = append(preCoords, leftPrev)
				neigh = append(neigh, Coord{curr.x - 1, curr.y})
			} else {

			}

		}
		if right, rightPrev, ok := checkRight(curr.x, curr.y, runes); ok {
			if !l.contains(&Point{x: right.x, y: right.y}) &&
				!slices.Contains(candidates, right) {
				candidates = append(candidates, right)
				preCoords = append(preCoords, rightPrev)
				neigh = append(neigh, Coord{curr.x + 1, curr.y})
			}
		}
		if up, upPrev, ok := checkUp(curr.x, curr.y, runes); ok {
			if !l.contains(&Point{x: up.x, y: up.y}) &&
				!slices.Contains(candidates, up) {
				candidates = append(candidates, up)
				preCoords = append(preCoords, upPrev)
				neigh = append(neigh, Coord{curr.x, curr.y - 1})
			}
		}
		if down, downPrev, ok := checkDown(curr.x, curr.y, runes); ok {
			if !l.contains(&Point{x: down.x, y: down.y}) &&
				!slices.Contains(candidates, down) {
				candidates = append(candidates, down)
				preCoords = append(preCoords, downPrev)
				neigh = append(neigh, Coord{curr.x, curr.y + 1})
			}
		}
		if len(candidates) == 0 {
			fmt.Println("len(candidates) == 0")
			if l.rollback(runes) == nil {
				panic("no more candidates; no solution found")
			}
			continue
		}
		if math.Abs(float64(curr.preX-neigh[0].x)) == 2 {
			curr.setChar('-', runes)
		} else if math.Abs(float64(curr.preY-neigh[0].y)) == 2 {
			curr.setChar('|', runes)
		} else if curr.preX > curr.x {
			if neigh[0].y > curr.y {
				curr.setChar('F', runes)
			} else if neigh[0].y < curr.y {
				curr.setChar('L', runes)
			}
		} else if neigh[0].x > curr.x {
			if curr.preY > curr.y {
				curr.setChar('F', runes)
			} else if curr.preY < curr.y {
				curr.setChar('L', runes)
			}
		} else if neigh[0].x < curr.x {
			if curr.preY > curr.y {
				curr.setChar('7', runes)
			} else if curr.preY < curr.y {
				curr.setChar('J', runes)
			}
		} else if curr.preX < curr.x {
			if neigh[0].y > curr.y {
				curr.setChar('7', runes)
			} else if neigh[0].y < curr.y {
				curr.setChar('J', runes)
			}
		}

		curr.candidates, curr.preCoords, curr.neigh = candidates, preCoords, neigh
		nextFr.x, nextFr.y = curr.candidates[0].x, curr.candidates[0].y
		nextFr.preX, nextFr.preY = curr.preCoords[0].x, curr.preCoords[0].y
		curr.candidates = slices.Delete(curr.candidates, 0, 1)
		curr.preCoords = slices.Delete(curr.preCoords, 0, 1)
		l.append(nextFr)
		l.print()
		printRunes(runes)
		fmt.Println()
	}
	return runes
}

func checkLeft(x, y int, runes [][]rune) (Coord, Coord, bool) {
	if x == 0 || runes[y][x-1] == 'J' || runes[y][x-1] == '7' || runes[y][x-1] == '|' || runes[y][x-1] == '#' {
		return Coord{}, Coord{}, false
	}
	if runes[y][x-1] == '.' {
		return Coord{x - 1, y}, Coord{x, y}, true
	}
	if runes[y][x-1] == '-' {
		return checkLeft(x-1, y, runes)
	}
	if runes[y][x-1] == 'L' {
		return checkUp(x-1, y, runes)
	}
	if runes[y][x-1] == 'F' {
		return checkDown(x-1, y, runes)
	}
	return Coord{}, Coord{}, false
}

func checkRight(x, y int, runes [][]rune) (Coord, Coord, bool) {
	if x == len(runes[0])-1 || runes[y][x+1] == 'L' || runes[y][x+1] == 'F' || runes[y][x+1] == '|' || runes[y][x+1] == '#' {
		return Coord{}, Coord{}, false
	}
	if runes[y][x+1] == '.' {
		return Coord{x + 1, y}, Coord{x, y}, true
	}
	if runes[y][x+1] == '-' {
		return checkRight(x+1, y, runes)
	}
	if runes[y][x+1] == 'J' {
		return checkUp(x+1, y, runes)
	}
	if runes[y][x+1] == '7' {
		return checkDown(x+1, y, runes)
	}
	return Coord{}, Coord{}, false
}

func checkUp(x, y int, runes [][]rune) (Coord, Coord, bool) {
	if y == 0 || runes[y-1][x] == 'L' || runes[y-1][x] == 'J' || runes[y-1][x] == '-' || runes[y-1][x] == '#' {
		return Coord{}, Coord{}, false
	}
	if runes[y-1][x] == '.' {
		return Coord{x, y - 1}, Coord{x, y}, true
	}
	if runes[y-1][x] == '|' {
		return checkUp(x, y-1, runes)
	}
	if runes[y-1][x] == '7' {
		return checkLeft(x, y-1, runes)
	}
	if runes[y-1][x] == 'F' {
		return checkRight(x, y-1, runes)
	}
	return Coord{}, Coord{}, false
}

func checkDown(x, y int, runes [][]rune) (Coord, Coord, bool) {
	if y == len(runes)-1 || runes[y+1][x] == '7' || runes[y+1][x] == 'F' || runes[y+1][x] == '-' || runes[y+1][x] == '#' {
		return Coord{}, Coord{}, false
	}
	if runes[y+1][x] == '.' {
		return Coord{x, y + 1}, Coord{x, y}, true
	}
	if runes[y+1][x] == '|' {
		return checkDown(x, y+1, runes)
	}
	if runes[y+1][x] == 'L' {
		return checkRight(x, y+1, runes)
	}
	if runes[y+1][x] == 'J' {
		return checkLeft(x, y+1, runes)
	}
	return Coord{}, Coord{}, false
}
