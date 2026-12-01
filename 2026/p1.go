package main

import (
	"fmt"
	"io"
	"math"
	"os"
)

func P1(fi *os.File, debug bool) {
	var id int
	max := 0
	idsCount := make([]int, 1000)
	for {
		_, err := fmt.Fscan(fi, &id)
		if err != nil {
			if err == io.EOF {
				break
			} else {
				panic(err)
			}
		}
		idsCount[id]++
		if idsCount[id] > max {
			max = idsCount[id]
		}
	}
	if debug {
		fmt.Println("max: ", max)
	}
	mulTotal := 1
	nextMax := max
	for res := 0; res < 3; {
		max = nextMax
		nextMax = 0
		if debug {
			fmt.Println("MAX:", max)
		}
		for i, value := range idsCount {
			if max == value {
				if debug {
					fmt.Println("found: ", i)
				}
				mulTotal = mulTotal * i
				res++
			} else {
				if value == 0 {
					continue
				}

				if value < max && value > nextMax {
					nextMax = value
				}
				if debug {
					fmt.Println("not found", i, value)
					fmt.Println("next:", nextMax)
				}
			}
		}
	}

	fmt.Println(mulTotal)
}

func P1_2(fi *os.File, debug bool) {
	var id int
	idsCount := make([]int, 1000)
	for {
		_, err := fmt.Fscan(fi, &id)
		if err != nil {
			if err == io.EOF {
				break
			} else {
				panic(err)
			}
		}
		idsCount[id]++
	}
	mulTotal := 1
	min := math.MaxInt32
	nextMin := 0
	for res := 0; res < 3; {
		min = nextMin
		nextMin = math.MaxInt32
		if debug {
			fmt.Println("MIN:", min)
		}
		for i, value := range idsCount {
			if value == 0 {
				continue
			}
			if min == value {
				if debug {
					fmt.Println("found: ", i)
				}
				mulTotal = mulTotal * i
				res++
			} else {
				if value > min && value < nextMin {
					nextMin = value
				}
				if debug {
					fmt.Println("not found", i, value)
					fmt.Println("next:", nextMin)
				}
			}
		}
	}

	fmt.Println(mulTotal)
}
