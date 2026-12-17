package main

import (
    // "bufio"
    // "cmp"
    "fmt"
    // "maps"
    "os"
    // "slices"
    "strings"
	// "strconv"
)

type Pair struct {
	From rune 
	To   rune 
}

func distanceRight(s *string, startChr, targetChr rune) int {
	runes := []rune(*s)	
	n := len(runes)
	startIdx, targetIdx := -1, -1
	for i, ru := range runes {
		if ru == startChr {
			startIdx = i
		}
		if ru == targetChr {
			targetIdx = i
		}
	}
	return (targetIdx - startIdx + n) % n 
}

func main() {
	// read the input 
	path := "input.txt"
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	program := strings.TrimSpace(string(data))
	fmt.Println(program)

	// built map of distance 
	waypoints := "roygbv"
	distances := make(map[Pair]int)
	for _, startChr := range waypoints {
		for _, targetChr := range waypoints {
			key := Pair{From: startChr, To: targetChr}
			if startChr == targetChr {
				distances[key] = len(waypoints)
			} else {
				distances[key] = distanceRight(&waypoints, key.From, key.To)
			}
		}
	}
	fmt.Println(distances)

	// so what is the total distance 
	total := 0 
	curr := 'r'
	for _, next := range program {
		key := Pair{From: curr, To: next}
		total += distances[key]
		curr = next
	}
	fmt.Println("Part1:", total)

	// optimal order 
	optimizedOrder := "rvbgyo"
	charFreq := make(map[rune]int)
	for _, c := range program {
		charFreq[c]++
	}
	optimalProgram := ""
	for _, c := range optimizedOrder {
		optimalProgram += strings.Repeat(string(c), charFreq[c])
	}

	total = 0 
	curr = 'r'
	for _, next := range optimalProgram {
		key := Pair{From: curr, To: next}
		total += distances[key]
		curr = next
	}
	fmt.Println("Part2:", total)
	
}