package main

import "fmt"

type Grid struct {
	size uint
	data [][]bool
}

func NewGrid(size uint) Grid {
	return Grid{
		size: uint(size),
		data: make([][]bool, size),
	}
}
func countAliveNeighbours(size uint, x uint, y uint) uint {
	return 0
}
func runGeneration(g Grid) Grid {
	//for each cell
	//count no.of alive neighbours
	//check for 4 rules
	return g
}
func Display(g Grid) string {
	return "hello"
}
func main() {
	fmt.Println("Welcome to Game of Life!")
	grid := NewGrid(10)
	//Initialize alive cells
	fmt.Print(Display(grid))

	for {

		nextGeneration := runGeneration(grid)
		fmt.Print(Display(nextGeneration))
		//sleep
	}
}
