package main

import (
	"fmt"
	"time"
)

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

			if grid.data[i][j] {
				if aliveNeighbours < uint(2) {
					ret.data[i][j] = false //Any live cell with fewer than two live neighbors dies (underpopulation).
				} else if aliveNeighbours == 2 || aliveNeighbours == 3 {
					ret.data[i][j] = true //Any live cell with two or three live neighbours lives on.
				} else if aliveNeighbours > uint(3) {
					ret.data[i][j] = false // Any live cell with more than three live neighbors dies (overpopulation).
				}

			} else {
				if aliveNeighbours == uint(3) {
					ret.data[i][j] = true // Any dead cell with exactly three live neighbors becomes alive (reproduction).

				}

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
	//fmt.Println("Welcome to Game of Life!")
	grid := NewGrid(8, 0, 0, 1, 1, 2, 0, 2, 1, 2, 2)
	//Initialize alive cells
	//fmt.Print(Display(grid))

	for {
		fmt.Print("\033[H\033[2J\033[3J") //clear screen
		fmt.Print(Display(grid))
		time.Sleep(1 * time.Second)
		grid = runGeneration(grid)
	}
}
