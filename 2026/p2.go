package main

import (
	"fmt"
	"io"
	"os"
)

func P2(fi *os.File, debug bool) {
	chunk := make([]byte, 128)
	var pat = map[byte]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}
	curPos := 0
	totalMov := 0
	patLen := 6
	for {
		n, err := fi.Read(chunk)
		if err != nil {
			if err == io.EOF {
				break
			} else {
				panic(err)
			}
		}
		for i := range n {
			nextPos := pat[chunk[i]]
			dist := (patLen + nextPos - curPos) % patLen
			if dist == 0 {
				dist = patLen
			}
			totalMov = totalMov + dist
			curPos = nextPos
		}
	}
	fmt.Println(totalMov)
}

func P2_2(fi *os.File, debug bool) {
	chunk := make([]byte, 128)
	var patList = []byte{'r', 'o', 'y', 'g', 'b', 'v'}
	// var pat = map[byte]int{
	// 	'r': 0,
	// 	'o': 1,
	// 	'y': 2,
	// 	'g': 3,
	// 	'b': 4,
	// 	'v': 5,
	// }
	var patCount = map[byte]int{
		'r': 0,
		'o': 0,
		'y': 0,
		'g': 0,
		'b': 0,
		'v': 0,
	}
	totalMov := 0
	patLen := 6
	for {
		n, err := fi.Read(chunk)
		if err != nil {
			if err == io.EOF {
				break
			} else {
				panic(err)
			}
		}
		for i := range n {
			patCount[chunk[i]]++
		}
	}
	curDif := 0
	for _, val := range patList {
		if patCount[val] == 0 {
			curDif++
			continue
		} else {
			maxDist := patCount[val]*patLen - curDif
			totalMov = totalMov + maxDist
			curDif = 1
		}
	}
	fmt.Println(totalMov)
}
