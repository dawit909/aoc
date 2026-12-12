package main

import (
	"fmt"
	"math"
)

func part1(seed string, start, length int) string {
	rst := seed
	i := 0
	for step := 1; len(rst) < start+1+length; step++ {
		cut := rst[step-1 : step-1+step]
		reversed := Reverse(cut)
		rst = rst + reversed
		i += step
		fmt.Println(step, rst)
	}
	return rst[start-1 : start-1+length]
}

func main() {
	// fmt.Println(main2(5, 60))
	// main2(5, 60)

	for i := 0; i < 16; i++ {
		fmt.Printf("%c", resolveChar("kpscdgjf", 100_000_000_000_000+1449+i))
		// fmt.Printf("%c", resolveChar("abcde", 60+i))
	}
	fmt.Println()
	// fmt.Println(part1("12345678", 1449, 16))
	// fmt.Println(part1("kpscdgjf", 1449, 16))
	// fmt.Println(part1("kpscdgjf", 100_000_000_000_000+1449, 16))
	// fmt.Println(part1("abcde", 60, 8))

}

func Reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func sumOfNumbs(n int) int {
	return n * (n + 1) / 2
}

func main2(initLen, start int) int {
	idx := start
	seqLen := 0
	i := 0
	for ; true; i++ {
		seqLen = initLen + sumOfNumbs(i)
		if seqLen > idx {
			seqLen = initLen + sumOfNumbs(i-1)
			i = i - 1
			break
		}
	}
	for true {
		diff := idx - seqLen
		if diff > 0 {
			idx = seqLen - diff
		}
		for j := 1; j <= seqLen+i; j++ {
			if j == seqLen {
				if j == idx {
					fmt.Printf("!")
				} else {
					fmt.Printf("|")
				}
			} else if j == idx {
				fmt.Printf("i")
			} else {
				fmt.Printf("_")
			}
		}
		seqLen -= i
		i--
		fmt.Println()
		// fmt.Println(idx)
		if idx <= initLen {
			break
		}
	}
	return idx
}

func resolveChar(seed string, pos1Based int) byte {
	initLen := len(seed)
	idx := pos1Based

	for idx > initLen {
		d := idx - initLen
		// Smallest k >= 1 such that k*(k+1)/2 >= d
		k := int(math.Sqrt(float64(2 * d)))
		for k*(k+1)/2 < d {
			k++
		}
		for k > 1 && (k-1)*k/2 >= d {
			k--
		}

		prevLen := initLen + (k-1)*k/2
		offset := idx - prevLen
		idx = 2*k - offset
	}

	return seed[idx-1]
}
