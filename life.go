package main

import "fmt"

type Grid struct {
	size uint
	data [][]bool
}

func NewGrid(size uint, live ...int) Grid {
	grid := Grid{
		size: size,
		data: make([][]bool, size), // create outer slice
	}

	for i := range grid.data {
		grid.data[i] = make([]bool, size) //creates inner slice
	}
	for i := 0; i < len(live); i += 2 {
		x := live[i]
		y := live[i+1]
		grid.data[x][y] = true
	}

	return grid
}
func b2i(b bool) uint {
	if b {
		return 1
	}
	return 0
}
func countAliveNeighbours(grid Grid, x uint, y uint) uint {
	s := grid.size - 1
	if grid.size == 1 {
		return uint(0)
	}
	if x == 0 && y == 0 { //top left corner
		return b2i(grid.data[x][y+1]) + b2i(grid.data[x+1][y]) + b2i(grid.data[x+1][y+1])
	}
	if x == 0 && y == s { //top right corner
		return b2i(grid.data[x][y-1]) + b2i(grid.data[x+1][y-1]) + b2i(grid.data[x+1][y])
	}
	if x == s && y == 0 { //bottom left corner
		return b2i(grid.data[x-1][y]) + b2i(grid.data[x-1][y+1]) + b2i(grid.data[x][y+1])
	}
	if x == s && y == s { //bottom right corner
		return b2i(grid.data[x-1][y]) + b2i(grid.data[x-1][y-1]) + b2i(grid.data[x][y-1])
	}
	if x == 0 { //top edge
		return b2i(grid.data[x][y-1]) + b2i(grid.data[x][y+1]) + b2i(grid.data[x+1][y-1]) + b2i(grid.data[x+1][y]) + b2i(grid.data[x+1][y+1])
	}
	if y == 0 { //left edge
		return b2i(grid.data[x-1][y]) + b2i(grid.data[x+1][y]) + b2i(grid.data[x-1][y+1]) + b2i(grid.data[x][y+1]) + b2i(grid.data[x+1][y+1])
	}
	if x == s { //bottom edge
		return b2i(grid.data[x][y-1]) + b2i(grid.data[x][y+1]) + b2i(grid.data[x-1][y-1]) + b2i(grid.data[x-1][y]) + b2i(grid.data[x-1][y+1])
	}
	if y == s { //right edge
		return b2i(grid.data[x-1][y]) + b2i(grid.data[x+1][y]) + b2i(grid.data[x-1][y-1]) + b2i(grid.data[x][y-1]) + b2i(grid.data[x+1][y-1])
	}
	return b2i(grid.data[x-1][y-1]) + b2i(grid.data[x-1][y]) + b2i(grid.data[x-1][y+1]) + b2i(grid.data[x][y-1]) + b2i(grid.data[x][y+1]) + b2i(grid.data[x+1][y-1]) + b2i(grid.data[x+1][y]) + b2i(grid.data[x+1][y+1])
}
func runGeneration(grid Grid) Grid {
	//for each cell
	//count no.of alive neighbours
	//check for 4 rules
	ret := NewGrid(grid.size)
	for i := 0; i < int(grid.size); i++ {
		for j := 0; j < int(grid.size); j++ {
			aliveNeighbours := countAliveNeighbours(grid, uint(i), uint(j))

			// 	Any live cell with fewer than two live neighbors dies (underpopulation).
			if grid.data[i][j] && aliveNeighbours < uint(2) {
				ret.data[i][j] = false
			}
			// Any live cell with two or three live neighbors lives on.
			if grid.data[i][j] && (aliveNeighbours == 2 || aliveNeighbours == 3) {
				ret.data[i][j] = true
			}
			// Any live cell with more than three live neighbors dies (overpopulation).
			if grid.data[i][j] && aliveNeighbours > uint(3) {
				ret.data[i][j] = false
			}
			// Any dead cell with exactly three live neighbors becomes alive (reproduction).
			if !grid.data[i][j] && aliveNeighbours == uint(3) {
				ret.data[i][j] = true
			}
		}

	}
	return ret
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
