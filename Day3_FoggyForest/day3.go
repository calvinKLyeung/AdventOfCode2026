package main

import (
    "bufio"
    // "cmp"
    "fmt"
    // "maps"
    "os"
    // "slices"
    // "strings"
	// "strconv"
)

func readGrid(path string) ([][]rune, error) {
	file, err := os.Open(path)
    if err != nil {
        panic(err)
    }
    defer file.Close()

	var grid [][]rune
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		grid = append(grid, []rune(scanner.Text()))
	}
	return grid, scanner.Err()
}

type Tree struct {
	r int 
	c int
}

// from start Tree, check all possible dimension of squares up til the (max - start)
func countSquares(forest [][]rune, startTree Tree, maxTree Tree) int {
	count := 0
	rowRange := maxTree.r - startTree.r
	colRange := maxTree.c - startTree.c
	maxDimension := min(rowRange, colRange)
	for i := 1; i < maxDimension; i++ {
		// grep the rest 3 corner, if all == #, count += 1
		topLeft := forest[startTree.r][startTree.c]
		topRight := forest[startTree.r][startTree.c + i]
		botLeft := forest[startTree.r + i][startTree.c]
		botRight := forest[startTree.r + i][startTree.c + i]
		if topLeft == '#' && topRight == '#' && botLeft == '#' && botRight == '#' {
			count++
			fmt.Println(startTree,
				Tree{r: startTree.r, c: startTree.c + i}, 
				Tree{r: startTree.r + i, c: startTree.c}, 
				Tree{r: startTree.r + i, c: startTree.c + i})
		}
	}
	return count
}

func main() {
	// read the input 
	path := "input.txt"

	forest, err := readGrid(path)
	if err != nil{
		panic(err)
	}
	fmt.Println(forest)

	for _, row := range forest {
		fmt.Println(string(row))
	}

	total := 0
	// iterate each tree, check all dimensions from 1 to n, if square formed, total++
	for i, row := range forest {
		for j, _ := range row {
			// fmt.Printf("grid[%d][%d] = %c\n", i, j, r)
			startTree := Tree{r: i, c: j}
			maxTree := Tree{r: len(forest), c: len(forest[0])}
			total += countSquares(forest, startTree, maxTree)
		}
	}
	fmt.Println("Part1:", total)

	
}