package main

import (
	"fmt"
	"io"
	"os"
	"slices"
)

type Pair struct {
	x int
	y int
}

func P3(fi *os.File, debug bool) {
	var line string
	lineCount := 0
	totalSquares := 0
	trees := make(map[int]bool, 4096)
	possibleSquares := make([][]Pair, 512)
	// Every line in the file
	for {
		_, err := fmt.Fscanln(fi, &line)
		if err != nil {
			if err == io.EOF {
				break
			} else {
				panic(err)
			}
		}
		width := len(line)
		lineTrees := make([]int, 0, width)
		lineTreeCount := 0
		offset := width * lineCount
		// Every character in the line
		for i := range width {
			// If tree
			if line[i] == '#' {
				trees[offset+i] = true
				lineTrees = append(lineTrees, i)
				// For every previous tree in the line
				for j := 0; j < lineTreeCount; j++ {
					start := lineTrees[j]
					end := i
					dif := end - start
					expectedLine := lineCount + dif
					if possibleSquares[expectedLine] == nil {
						possibleSquares[expectedLine] = make([]Pair, 0, 512)
					}
					if debug {
						fmt.Println("possible square at line", lineCount, ":", start, end, "line", expectedLine)
					}
					possibleSquares[expectedLine] = append(possibleSquares[expectedLine], Pair{start, end})
				}
				lineTreeCount++
			}
		}
		if possibleSquares[lineCount] != nil {
			for _, val := range possibleSquares[lineCount] {
				if slices.Contains(lineTrees, val.x) && slices.Contains(lineTrees, val.y) {
					if debug {
						fmt.Println("Confirmed square at line", lineCount, ":", val.x, val.y)
						fmt.Println(lineTrees)
					}
					totalSquares++
				}
			}
		}
		lineCount++
	}
	fmt.Println(totalSquares)
}

func P3_2(fi *os.File, debug bool) {
	var line string
	lineCount := 0
	totalSquares := 0
	isTree := make(map[int]bool, 4096)
	trees := make([]int, 0, 4096)
	// Every line in the file
	for {
		_, err := fmt.Fscanln(fi, &line)
		if err != nil {
			if err == io.EOF {
				break
			} else {
				panic(err)
			}
		}
		width := len(line)
		lineTreeCount := 0
		offset := width * lineCount
		// Every character in the line
		for i := range width {
			// If tree
			if line[i] == '#' {
				// For every previous tree in the grid
				treeCount := len(trees)
				isTree[offset+i] = true
				trees = append(trees, offset+i)
				x2 := i
				y2 := lineCount
				for j := 0; j < treeCount; j++ {
					pt := trees[j]
					x1 := pt % width
					y1 := pt / width
					if y1 == lineCount {
						continue
					}
					dif := (i - x1) + (lineCount - y1)
					// Not possible
					if dif%2 == 1 {
						continue
					}
					adj := dif / 2
					x3 := x1 + adj
					y3 := y2 - adj
					x4 := x2 - adj
					y4 := y1 + adj
					// Avoid counting twice
					if y3 > y2 || y4 > y2 {
						continue
					}
					// Out of bounds
					if x3 < 0 || x3 >= width || y3 < 0 || x4 < 0 || x4 >= width || y4 < 0 {
						continue
					}
					if isTree[y3*width+x3] && isTree[y4*width+x4] {
						totalSquares++
					}
				}
				lineTreeCount++
			}
		}
		lineCount++
	}
	fmt.Println(totalSquares)
}
