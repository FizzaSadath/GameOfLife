package main

import "fmt"

type Grid struct {
	size uint
	data [][]bool
}

func NewGrid(size uint) Grid {
	grid := Grid{
		size: size,
		data: make([][]bool, size), // create outer slice
	}

	for i := range grid.data {
		grid.data[i] = make([]bool, size) //creates inner slice
	}

	return grid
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
	grid := NewGrid(3)
	//fmt.Print(grid.data)
	//Initialize alive cells
	fmt.Print(Display(grid))

	for {

		nextGeneration := runGeneration(grid)
		fmt.Print(Display(nextGeneration))
		//sleep
	}
}
