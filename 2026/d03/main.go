package main

import (
	"fmt"
	"os"
	"strings"
)

type Coord struct {
	x int
	y int
}

type CoordMap map[Coord]bool

func (cs CoordMap) isTree(x, y int) bool {
	return cs[Coord{x: x, y: y}]
}

func main() {
	input, _ := os.ReadFile("input.txt")
	rows := strings.Split(string(input), "\n")
	coords := CoordMap{}
	for y, r := range rows {
		for x, v := range r {
			if v != '#' {
				continue
			}
			coords[Coord{x: x, y: y}] = true
		}
	}

	cnt1 := 0
	cnt2 := 0
	for c1 := range coords {
		for c2 := range coords {
			if c1 == c2 {
				continue
			}
			dx := c2.x - c1.x
			dy := c2.y - c1.y
			c3 := Coord{c2.x - dy, c2.y + dx}
			c4 := Coord{c1.x - dy, c1.y + dx}

			if coords.isTree(c3.x, c3.y) &&
				coords.isTree(c4.x, c4.y) {
				if c1.y == c2.y {
					cnt1++
				}
				cnt2++
			}
		}
	}

	fmt.Println(cnt1 / 2)
	fmt.Println(cnt2 / 4)
}
