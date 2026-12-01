package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
)

var bits = [...]int{
	1, 2, 4, 8, 16, 32, 64, 128, 256, 512,
}

type WiringPair struct {
	value   int
	pathLen int
}

type Queue10 struct {
	data []WiringPair
}

func newQueue() Queue10 {
	return Queue10{make([]WiringPair, 0, 10000)}
}

func (q *Queue10) push(newValue, pathLen int) {
	q.data = append(q.data, WiringPair{newValue, pathLen})
	// fmt.Println("pushed", q.data)
}

func (q *Queue10) pull() WiringPair {
	v := q.data[0]
	q.data = q.data[1:]
	// fmt.Println("pulled", q.data)cd
	return v
}

func P10(fi *os.File, debug bool) {

	scanner := bufio.NewScanner(fi)
	scanner.Split(bufio.ScanWords)
	sum := 0
	for scanner.Scan() {

		if err := scanner.Err(); err != nil {
			if err == io.EOF {
				break
			}
			panic(err)
		}
		lights := scanner.Text()
		lights = lights[1 : len(lights)-1]
		n := len(lights)
		lightValue := 0
		for i := range n {
			if lights[i] == '#' {
				lightValue = lightValue ^ bits[i]
			}
		}
		if debug {
			fmt.Println(lightValue)
		}
		buttonWirings := make([]int, 0, 10)
		for scanner.Scan() {
			if err := scanner.Err(); err != nil {
				if err == io.EOF {
					break
				}
				panic(err)
			}
			nums := scanner.Text()
			if nums[0] == '{' {
				break
			}
			nums = nums[1 : len(nums)-1]
			buttons := strings.Split(nums, ",")
			value := 0
			for _, j := range buttons {
				value = value ^ bits[j[0]-48]
			}
			buttonWirings = append(buttonWirings, value)
		}
		if debug {
			fmt.Println(buttonWirings)
		}
		b := findShortestArrangement(lightValue, buttonWirings)
		if debug {
			fmt.Println(b)
		}
		sum = sum + b
	}
	fmt.Println(sum)
}

func findShortestArrangement(value int, wirings []int) int {
	q := newQueue()
	visited := make(map[int]bool)
	q.push(value, 1)
	visited[value] = true
	for len(q.data) > 0 {
		testingPair := q.pull()
		for _, w := range wirings {
			r := testingPair.value ^ w
			if r == 0 {
				return testingPair.pathLen
			}
			if _, ok := visited[r]; !ok {
				visited[r] = true
				q.push(r, testingPair.pathLen+1)
			}
		}

	}
	return 0
}

func P10_2(fi *os.File, debug bool) {
	scanner := bufio.NewScanner(fi)
	scanner.Split(bufio.ScanWords)
	sum := 0
	for scanner.Scan() {
		if err := scanner.Err(); err != nil {
			if err == io.EOF {
				break
			}
			panic(err)
		}
		scanner.Text()
		buttonWirings := make([][]int, 0, 20)
		buttonPos := make([][]int, 10)
		freq := make([]int, 10)
		for bwCount := 0; scanner.Scan(); bwCount++ {
			if err := scanner.Err(); err != nil {
				if err == io.EOF {
					break
				}
				panic(err)
			}
			nums := scanner.Text()

			if nums[0] == '{' {
				nums = nums[1 : len(nums)-1]
				nums1 := strings.Split(nums, ",")
				joltage := make([]int, len(nums1))
				for i, j := range nums1 {
					joltage[i], _ = strconv.Atoi(j)
				}
				if debug {
					fmt.Println(joltage)
					fmt.Println(buttonWirings)
					fmt.Println(buttonPos)
				}
				presses := countMinimumPresses(joltage, buttonWirings, buttonPos)
				if debug {
					fmt.Println(presses)

				}
				sum = sum + presses
				break
			}

			nums = nums[1 : len(nums)-1]
			buttons := strings.Split(nums, ",")
			value := make([]int, len(buttons))
			for i, j := range buttons {
				value[i], _ = strconv.Atoi(j)
				if buttonPos[value[i]] == nil {
					buttonPos[value[i]] = make([]int, 0, 20)
				}
				buttonPos[value[i]] = append(buttonPos[value[i]], bwCount)
				freq[value[i]]++
			}
			buttonWirings = append(buttonWirings, value)
		}
		// if debug {
		// 	fmt.Println(buttonWirings)
		// 	for i, a := range freq {
		// 		if a == 1 {
		// 			fmt.Println("only", i)
		// 		}
		// 	}
		// }

	}

	fmt.Println(sum)
}

func countMinimumPresses(joltage []int, buttonWirings, buttonPos [][]int) int {
	matrix := buildMatrix(joltage, buttonPos, buttonWirings)
	for i := range joltage {
		for j := range joltage {
			if slices.Contains(buttonPos[i], j) {
				fmt.Print(1)
			} else {
				fmt.Print(0)
			}
		}
		fmt.Println()
	}
	return matrix[0][0]
}

func buildMatrix(joltage []int, buttonWirings, buttonPos [][]int) [][]int {
	solvedRows := make(map[int]bool)
	results := slices.Clone(joltage)
	matrix := buttonPos[:len(joltage)]
	for i := range matrix {
		if len(matrix[i]) == 1 {
			if matrix[i][0] == i {
				continue
			}
			j := matrix[i][0]
			aux := matrix[j]
			matrix[j] = matrix[i]
			matrix[i] = aux
			results[j] = results[j] ^ results[i]
			results[i] = results[j] ^ results[i]
			results[j] = results[j] ^ results[i]
			solvedRows[j] = true
			i--
		}
	}
	// for i := range buttonPos {
	// 	for j := i + 1; j < len(buttonPos); j++ {
	// 		// if value is 1
	// 		if slices.Contains(buttonPos[j], i) {
	// 			// if the column and row are equal we are good
	// 			if i == j {
	// 				break
	// 			}
	// 			// if not interchange
	// 			aux := buttonPos[j]
	// 			buttonPos[j] = buttonPos[i]
	// 			buttonPos[i] = aux
	// 			results[j] = results[j] ^ results[i]
	// 			results[i] = results[j] ^ results[i]
	// 			results[j] = results[j] ^ results[i]
	// 			break
	// 		}
	// 	}
	// 	for k := i + 1; k < len(buttonPos); k++ {
	// 		// if value in column is 1 substract the row with 1 in the diagonal
	// 		if slices.Contains(buttonPos[k], i) {

	// 		}
	// 	}
	// }
	return buttonPos
}

// func countMinimumPresses(joltage []int, buttonWirings, buttonPos [][]int) int {
// 	min := 0
// 	mand := make([]int, 0, len(buttonWirings))
// 	mandPos := make([]int, 0, len(buttonWirings))
// 	buttonPresses := make([]int, len(buttonWirings))
// 	for i, bPos := range buttonPos {
// 		if len(bPos) == 1 {
// 			mand = append(mand, bPos[0])
// 			mandPos = append(mandPos, i)
// 		}
// 	}
// 	for len(mand) > 0 {
// 		max := 0
// 		maxJ := 0
// 		maxI := 0
// 		for i, j := range mand {
// 			if joltage[j] > max {
// 				max = joltage[j]
// 				maxJ = j
// 				maxI = i
// 			}
// 		}
// 		joltage = applyButtons(joltage, buttonWirings[maxJ], mandPos[maxI])
// 		min = min + mandPos[maxI]
// 		buttonWirings = slices.Delete(buttonWirings, maxJ, maxJ+1)
// 		mand = slices.Delete(mand, maxI, maxI+1)
// 		mandPos = slices.Delete(mandPos, maxI, maxI+1)
// 	}
// 	pIndex := 0
// 	priorityList := make([]int, len(buttonWirings))
// 	for !isFinished(joltage) && pIndex < len(buttonWirings) {
// 		maxLen := 0
// 		toP := 0
// 		maxAllJolt := 0
// 		for i, a := range buttonWirings {
// 			visited := false
// 			for aux := 0; aux < pIndex; aux++ {
// 				if i == priorityList[aux] {
// 					visited = true
// 					break
// 				}
// 			}
// 			if visited {
// 				continue
// 			}
// 			if len(a) > maxLen {
// 				maxLen = len(a)
// 				toP = i
// 				continue
// 			}
// 			if len(a) == maxLen {
// 				maxJoltage := 0
// 				for _, b := range a {
// 					if joltage[b] > maxJoltage {
// 						maxJoltage = joltage[b]
// 					}
// 				}
// 				if maxJoltage > maxAllJolt {
// 					toP = i
// 				}
// 				continue
// 			}
// 		}
// 		priorityList[pIndex] = toP
// 		pIndex++
// 		fmt.Println("before", joltage, buttonWirings, toP)
// 		joltage, buttonPresses[toP] = tryApplyButtons(joltage, buttonWirings[toP])
// 		fmt.Println("after", joltage)
// 		min = min + buttonPresses[toP]
// 	}
// 	return min
// }

// func countMinimumPresses(joltage []int, buttonWirings, buttonPos [][]int) int {
// 	remainingBPos := slices.Clone(buttonPos)
// 	nextJoltages := [][]int{joltage}
// 	nextPresses := []int{0}
// 	minPresses := 100000000000
// 	for range len(remainingBPos) {
// 		// fmt.Println(remainingBPos)
// 		// fmt.Println(nextJoltages)
// 		minLen := len(joltage)
// 		selPos := 0
// 		for i, j := range remainingBPos {
// 			if len(j) < minLen && len(j) > 0 {
// 				minLen = len(j)
// 				selPos = i
// 			}
// 		}
// 		curJoltages := slices.Clone(nextJoltages)
// 		curPresses := slices.Clone(nextPresses)
// 		nextJoltages = make([][]int, 0, 1000)
// 		nextPresses = make([]int, 0, 1000)
// 		for k, l := range curJoltages {
// 			presses, newVJoltages := minimumPresses(l, buttonWirings, buttonPos, selPos)
// 			// fmt.Println(presses, newVJoltages)
// 			previousPresses := curPresses[k]
// 			finalPresses := presses + previousPresses
// 			if slices.ContainsFunc(newVJoltages, isFinished) {
// 				if finalPresses < minPresses {
// 					minPresses = finalPresses
// 					// fmt.Println("out", finalPresses)
// 				}
// 			}
// 			nextJoltages = append(nextJoltages, newVJoltages...)
// 			for range newVJoltages {
// 				nextPresses = append(nextPresses, finalPresses)
// 			}
// 		}
// 		remainingBPos[selPos] = []int{}
// 	}
// 	return minPresses
// }

// // Returns presses, validJoltages
// func minimumPresses(joltage []int, buttonWirings, buttonPos [][]int, joltageIndex int) (int, [][]int) {
// 	maxPresses, totalPossiblePresses := getMaxPresses(joltage, buttonPos[joltageIndex], buttonWirings)
// 	// fmt.Println(joltage, maxPresses, totalPossiblePresses, joltageIndex)
// 	// Is not possible to reach joltage. Invalid path
// 	if totalPossiblePresses < joltage[joltageIndex] {
// 		return totalPossiblePresses, [][]int{}
// 	}
// 	validJ := validJoltages(joltage, buttonPos[joltageIndex], buttonWirings, maxPresses[0], joltageIndex)

// 	return joltage[joltageIndex], validJ
// }

// func validJoltages(joltage, buttonPosFor []int, buttonWirings [][]int, maxPresses, targetIndex int) [][]int {
// 	primaryJoltage := slices.Clone(joltage)
// 	validJ := make([][]int, 0, 1000)
// 	if joltage[targetIndex] == 0 {
// 		return [][]int{joltage}
// 	}
// 	// fmt.Println(buttonPosFor)
// 	if len(buttonPosFor) == 1 {
// 		newJoltage := applyButtons(primaryJoltage, buttonWirings[buttonPosFor[0]], maxPresses)
// 		if newJoltage[targetIndex] > 0 {
// 			return [][]int{}
// 		}
// 		return [][]int{newJoltage}
// 	}
// 	for mp := maxPresses; mp >= 0; mp-- {
// 		newJoltage := applyButtons(primaryJoltage, buttonWirings[buttonPosFor[0]], mp)
// 		np := getSingleMaxPresses(newJoltage, buttonWirings[buttonPosFor[1]])
// 		// fmt.Println(mp, np, newJoltage)
// 		vJoltages := validJoltages(newJoltage, buttonPosFor[1:], buttonWirings, np, targetIndex)
// 		validJ = append(validJ, vJoltages...)
// 	}
// 	return validJ
// }

// // return maxPresses, total presses
// func getMaxPresses(joltage, buttonPosFor []int, buttonWirings [][]int) ([]int, int) {
// 	maxPresses := make([]int, len(buttonPosFor))
// 	totalPossiblePresses := 0
// 	for i, j := range buttonPosFor {
// 		wiring := buttonWirings[j]
// 		mp := joltage[wiring[0]]
// 		for _, l := range wiring {
// 			if joltage[l] < mp {
// 				mp = joltage[l]
// 			}
// 		}
// 		maxPresses[i] = mp
// 		totalPossiblePresses = totalPossiblePresses + mp
// 	}
// 	return maxPresses, totalPossiblePresses
// }

// func getSingleMaxPresses(joltage, buttonWiring []int) int {
// 	mp := joltage[buttonWiring[0]]
// 	for _, l := range buttonWiring {
// 		if joltage[l] < mp {
// 			mp = joltage[l]
// 		}
// 	}
// 	return mp
// }

// func isFinished(joltage []int) bool {
// 	for _, a := range joltage {
// 		if a != 0 {
// 			return false
// 		}
// 	}
// 	return true
// }

// func applyButtons(joltage, buttons []int, times int) []int {
// 	primaryJoltage := slices.Clone(joltage)
// 	for _, j := range buttons {
// 		primaryJoltage[j] = primaryJoltage[j] - times
// 	}
// 	return primaryJoltage
// }

// // return joltage, buttonPresses
// func tryApplyButtons(joltage, buttons []int) ([]int, int) {
// 	min := joltage[buttons[0]]
// 	for _, j := range buttons {
// 		if joltage[j] < min {
// 			min = joltage[j]
// 		}
// 	}
// 	// fmt.Println("buttons", joltage, buttons, min)
// 	for _, j := range buttons {
// 		joltage[j] = joltage[j] - min
// 	}
// 	// fmt.Println("buttons after", joltage, buttons, min)
// 	return joltage, min
// }
