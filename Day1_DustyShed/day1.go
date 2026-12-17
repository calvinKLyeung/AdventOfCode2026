package main

import (
    "bufio"
    "cmp"
    "fmt"
    "maps"
    "os"
    "slices"
    "strings"
	"strconv"
)

func main() {
    counts := countLines("input.txt")
    top3 := topN(counts, 3)
	fmt.Println(top3)

	top_product := 1
	for _, s := range top3 {
		n, _ := strconv.Atoi(s)
		top_product *= n
	}
	fmt.Println("Part1:", top_product)

	bot3 := botN(counts, 3)
	fmt.Println(bot3)

	bot_product := 1
	for _, s := range bot3 {
		n, _ := strconv.Atoi(s)
		bot_product *= n
	}
	fmt.Println("Part2:", bot_product)
}



func countLines(path string) map[string]int {
    file, err := os.Open(path)
    if err != nil {
        panic(err)
    }
    defer file.Close()

    counts := map[string]int{}
    scanner := bufio.NewScanner(file)
    for scanner.Scan() {
        if line := strings.TrimSpace(scanner.Text()); line != "" {
            counts[line]++
        }
    }
    return counts
}

func topN(counts map[string]int, n int) []string {
    keys := slices.SortedFunc(maps.Keys(counts), func(a, b string) int {
        return cmp.Compare(counts[b], counts[a])   // highest first
    })
    return keys[:min(n, len(keys))]
}

func botN(counts map[string]int, n int) []string {
    keys := slices.SortedFunc(maps.Keys(counts), func(a, b string) int {
        return cmp.Compare(counts[a], counts[b])   // lowest first
    })
    return keys[:min(n, len(keys))]
}