package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
)

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var lines [][]string
	col := make(map[string]int)
	getCol := func(name string) int {
		if idx, ok := col[name]; ok {
			return idx
		}
		idx := len(col)
		col[name] = idx
		return idx
	}

	// Pass 1: parse lines and assign a column index to every location name
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) == 0 {
			continue
		}
		lines = append(lines, fields)

		getCol(fields[0])
		switch fields[2] {
		case "between":
			getCol(fields[3])
			getCol(fields[5])
		case "at":
			// no referenced locations
		default: // "from"
			getCol(fields[4])
		}
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	// Pass 2: build augmented matrix [A | bx | by]
	n := len(col)
	M := make([][]float64, len(lines))
	for r, fields := range lines {
		row := make([]float64, n+2)
		switch fields[2] {
		case "between":
			row[col[fields[0]]] = 2
			row[col[fields[3]]] = -1
			row[col[fields[5]]] = -1
		case "at":
			x, y := parseCoords(fields[3])
			row[col[fields[0]]] = 1
			row[n] = x
			row[n+1] = y
		default: // "from"
			dx, dy := parseCoords(fields[2])
			row[col[fields[0]]] = 1
			row[col[fields[4]]] = -1
			row[n] = dx
			row[n+1] = dy
		}
		M[r] = row
	}

	fmt.Println(len(M))
	fmt.Println(len(col))

	// Gauss-Jordan elimination to RREF
	pivotRow := 0
	pivotRowForCol := make(map[int]int)
	for c := 0; c < n && pivotRow < len(M); c++ {
		best := pivotRow
		for r := pivotRow + 1; r < len(M); r++ {
			if math.Abs(M[r][c]) > math.Abs(M[best][c]) {
				best = r
			}
		}
		if math.Abs(M[best][c]) < 1e-9 {
			continue
		}

		M[pivotRow], M[best] = M[best], M[pivotRow]

		div := M[pivotRow][c]
		for j := c; j < n+2; j++ {
			M[pivotRow][j] /= div
		}

		for r := 0; r < len(M); r++ {
			if r == pivotRow {
				continue
			}
			factor := M[r][c]
			if math.Abs(factor) < 1e-9 {
				continue
			}
			for j := c; j < n+2; j++ {
				M[r][j] -= factor * M[pivotRow][j]
			}
		}

		pivotRowForCol[c] = pivotRow
		pivotRow++
	}

	printPoint := func(name string) {
		c, ok := col[name]
		if !ok {
			fmt.Printf("%s: not in input\n", name)
			return
		}
		r, ok := pivotRowForCol[c]
		if !ok {
			fmt.Printf("%s: undetermined (free variable)\n", name)
			return
		}

		// for j := 0; j < n; j++ {
		// 	if j != c && math.Abs(M[r][j]) > 1e-9 {
		// 		fmt.Printf("%s: undetermined (still depends on other variables)\n", name)
		// 		return
		// 	}
		// }

		fmt.Printf("%s: %d,%d\n", name, int(math.Round(M[r][n])), int(math.Round(M[r][n+1])))
		fmt.Println(M[r])
	}

	printPoint("SHOVEL")
	printPoint("X")
	printPoint("FDSR")

}

func parseCoords(s string) (float64, float64) {
	xs, ys, _ := strings.Cut(s, ",")
	x, err := strconv.Atoi(xs)
	if err != nil {
		log.Fatal(err)
	}
	y, err := strconv.Atoi(ys)
	if err != nil {
		log.Fatal(err)
	}
	return float64(x), float64(y)
}
