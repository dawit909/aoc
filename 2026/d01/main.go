package main

import (
	"fmt"
	"strconv"
	"strings"
)

var input string = ""

func main() {
	inputSplit := strings.Split(input, "\n")
	counts := map[int]int{}

	for _, v := range inputSplit {
		i, err := strconv.Atoi(v)
		if err != nil {
			panic(err)
		}
		counts[i]++
	}

	rst := 1

	for i := 0; i < 3; i++ {
		m := nextMin(rst, counts)
		rst *= m
		fmt.Println(m)
	}

	fmt.Println(rst)
}

func nextMax(multiplied int, counts map[int]int) int {
	maxI := -1
	maxC := -1
	for id, c := range counts {
		if multiplied != 1 && multiplied%id == 0 {
			continue
		}
		if c > maxC {
			maxI = id
			maxC = c
		}
	}
	return maxI
}

func nextMin(multiplied int, counts map[int]int) int {
	minI := -1
	minC := 1000
	for id, c := range counts {
		if multiplied != 1 && multiplied%id == 0 {
			continue
		}
		if c < minC {
			minI = id
			minC = c
		}
	}
	return minI
}
