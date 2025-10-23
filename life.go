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
func Display(grid Grid) string {
	result := ""
	for i := 0; i < int(grid.size); i++ {
		for j := 0; j < int(grid.size); j++ {
			if grid.data[i][j] {
				result += "* "
			} else {
				result += ". "
			}
		}
		result += "\n"

	}
	return result
}
func main() {
	fmt.Println("Welcome to Game of Life!")
	grid := NewGrid(3)
	grid.data[0][0] = true
	grid.data[2][2] = true
	fmt.Println(grid.data)
	//Initialize alive cells
	fmt.Print(Display(grid))

	// for {

	// 	nextGeneration := runGeneration(grid)
	// 	fmt.Print(Display(nextGeneration))
	// 	//sleep
	// }
}
