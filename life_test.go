package main

import (
	"fmt"
	"reflect"
	"testing"
)

func TestNewGrid(t *testing.T) {
	grid := NewGrid(3, 0, 0, 0, 1)
	if grid.size != 3 {
		t.Errorf("Expected 3 but got %d\n", grid.size)
	}
	if len(grid.data) != 3 {
		t.Errorf("Expected 3 but got %d\n", len(grid.data))
	}
	for i := 0; i < int(grid.size); i++ {
		if len(grid.data[i]) != 3 {
			t.Errorf("Expected 3 but got %d\n", len(grid.data[i]))
		}
		for j := 0; j < int(grid.size); j++ {
			if (i == 0 && j == 0) || (i == 0 && j == 1) { //true cells
				if !grid.data[i][j] {
					t.Errorf("Expected true but got false!\n")
				}
			} else {
				if grid.data[i][j] {
					t.Errorf("Expected false but got true!\n")
				}
			}
		}
	}

}
func TestDisplay(t *testing.T) {
	grid := NewGrid(2, 0, 0, 1, 1)
	actual := Display(grid)
	expected := "* . \n. * \n"
	fmt.Println(expected)
	if actual != expected {
		t.Errorf("Expected %s but got %s!\n", expected, actual)
	}
}
func TestCountSingleGrid(t *testing.T) {
	grid := NewGrid(1)
	actual := countAliveNeighbours(grid, 0, 0)
	expected := uint(0)
	if actual != expected {
		t.Errorf("Expected %d but got %d!\n", expected, actual)
	}

}

func TestCountCornerTopLeft(t *testing.T) {
	grid := NewGrid(4, 0, 0, 0, 1)
	actual := countAliveNeighbours(grid, 0, 0)
	expected := uint(1)
	if actual != expected {
		t.Errorf("Expected %d but got %d!\n", expected, actual)
	}
	grid = NewGrid(4, 0, 0, 0, 1, 1, 1)
	actual = countAliveNeighbours(grid, 0, 0)
	expected = uint(2)
	if actual != expected {
		t.Errorf("Expected %d but got %d!\n", expected, actual)
	}
	grid = NewGrid(4, 0, 0, 0, 1, 1, 1, 1, 0)
	actual = countAliveNeighbours(grid, 0, 0)
	expected = uint(3)
	if actual != expected {
		t.Errorf("Expected %d but got %d!\n", expected, actual)
	}

}
func TestCountCornerTopRight(t *testing.T) {
	grid := NewGrid(4, 0, 3, 0, 2)
	actual := countAliveNeighbours(grid, 0, 3)
	expected := uint(1)
	if actual != expected {
		t.Errorf("Expected %d but got %d!\n", expected, actual)
	}
	grid = NewGrid(4, 0, 0, 0, 1, 1, 1)
	actual = countAliveNeighbours(grid, 0, 0)
	expected = uint(2)
	if actual != expected {
		t.Errorf("Expected %d but got %d!\n", expected, actual)
	}
	grid = NewGrid(4, 0, 0, 0, 1, 1, 1, 1, 0)
	actual = countAliveNeighbours(grid, 0, 0)
	expected = uint(3)
	if actual != expected {
		t.Errorf("Expected %d but got %d!\n", expected, actual)
	}

}
func TestCountCornerBottomLeft(t *testing.T) {
	grid := NewGrid(4, 2, 0)
	actual := countAliveNeighbours(grid, 3, 0)
	expected := uint(1)
	if actual != expected {
		t.Errorf("Expected %d but got %d!\n", expected, actual)
	}
	grid = NewGrid(4, 2, 0, 2, 1)
	actual = countAliveNeighbours(grid, 3, 0)
	expected = uint(2)
	if actual != expected {
		t.Errorf("Expected %d but got %d!\n", expected, actual)
	}
	grid = NewGrid(4, 2, 0, 2, 1, 3, 1)
	actual = countAliveNeighbours(grid, 3, 0)
	expected = uint(3)
	if actual != expected {
		t.Errorf("Expected %d but got %d!\n", expected, actual)
	}

}
func TestCountCornerBottomRight(t *testing.T) {
	grid := NewGrid(4, 3, 2)
	actual := countAliveNeighbours(grid, 3, 3)
	expected := uint(1)
	if actual != expected {
		t.Errorf("Expected %d but got %d!\n", expected, actual)
	}
	grid = NewGrid(4, 3, 2, 2, 3)
	actual = countAliveNeighbours(grid, 3, 3)
	expected = uint(2)
	if actual != expected {
		t.Errorf("Expected %d but got %d!\n", expected, actual)
	}
	grid = NewGrid(4, 3, 2, 2, 3, 2, 2)
	actual = countAliveNeighbours(grid, 3, 3)
	expected = uint(3)
	if actual != expected {
		t.Errorf("Expected %d but got %d!\n", expected, actual)
	}

}
func TestCountTopEdge(t *testing.T) {
	grid := NewGrid(4, 0, 0)
	actual := countAliveNeighbours(grid, 0, 1)
	expected := uint(1)
	if actual != expected {
		t.Errorf("Expected %d but got %d!\n", expected, actual)
	}
	grid = NewGrid(4, 0, 0, 0, 2)
	actual = countAliveNeighbours(grid, 0, 1)
	expected = uint(2)
	if actual != expected {
		t.Errorf("Expected %d but got %d!\n", expected, actual)
	}
	grid = NewGrid(4, 0, 0, 0, 2, 1, 0)
	actual = countAliveNeighbours(grid, 0, 1)
	expected = uint(3)
	if actual != expected {
		t.Errorf("Expected %d but got %d!\n", expected, actual)
	}
	grid = NewGrid(4, 0, 0, 0, 2, 1, 0, 1, 1)
	actual = countAliveNeighbours(grid, 0, 1)
	expected = uint(4)
	if actual != expected {
		t.Errorf("Expected %d but got %d!\n", expected, actual)
	}
	grid = NewGrid(4, 0, 0, 0, 2, 1, 0, 1, 1, 1, 2)
	actual = countAliveNeighbours(grid, 0, 1)
	expected = uint(5)
	if actual != expected {
		t.Errorf("Expected %d but got %d!\n", expected, actual)
	}
}
func TestCountLeftEdge(t *testing.T) {
	grid := NewGrid(4, 0, 0)
	actual := countAliveNeighbours(grid, 1, 0)
	expected := uint(1)
	if actual != expected {
		t.Errorf("Expected %d but got %d!\n", expected, actual)
	}
	grid = NewGrid(4, 0, 0, 2, 0)
	actual = countAliveNeighbours(grid, 1, 0)
	expected = uint(2)
	if actual != expected {
		t.Errorf("Expected %d but got %d!\n", expected, actual)
	}
	grid = NewGrid(4, 0, 0, 2, 0, 0, 1)
	actual = countAliveNeighbours(grid, 1, 0)
	expected = uint(3)
	if actual != expected {
		t.Errorf("Expected %d but got %d!\n", expected, actual)
	}
	grid = NewGrid(4, 0, 0, 2, 0, 0, 1, 1, 1)
	actual = countAliveNeighbours(grid, 1, 0)
	expected = uint(4)
	if actual != expected {
		t.Errorf("Expected %d but got %d!\n", expected, actual)
	}
	grid = NewGrid(4, 0, 0, 2, 0, 0, 1, 1, 1, 2, 1)
	actual = countAliveNeighbours(grid, 1, 0)
	expected = uint(5)
	if actual != expected {
		t.Errorf("Expected %d but got %d!\n", expected, actual)
	}
}
func TestCountBottomEdge(t *testing.T) {
	grid := NewGrid(4, 3, 0)
	actual := countAliveNeighbours(grid, 3, 1)
	expected := uint(1)
	if actual != expected {
		t.Errorf("Expected %d but got %d!\n", expected, actual)
	}
	grid = NewGrid(4, 3, 0, 3, 2)
	actual = countAliveNeighbours(grid, 3, 1)
	expected = uint(2)
	if actual != expected {
		t.Errorf("Expected %d but got %d!\n", expected, actual)
	}
	grid = NewGrid(4, 3, 0, 3, 2, 2, 0)
	actual = countAliveNeighbours(grid, 3, 1)
	expected = uint(3)
	if actual != expected {
		t.Errorf("Expected %d but got %d!\n", expected, actual)
	}
	grid = NewGrid(4, 3, 0, 3, 2, 2, 0, 2, 1)
	actual = countAliveNeighbours(grid, 3, 1)
	expected = uint(4)
	if actual != expected {
		t.Errorf("Expected %d but got %d!\n", expected, actual)
	}
	grid = NewGrid(4, 3, 0, 3, 2, 2, 0, 2, 1, 2, 2)
	actual = countAliveNeighbours(grid, 3, 1)
	expected = uint(5)
	if actual != expected {
		t.Errorf("Expected %d but got %d!\n", expected, actual)
	}
}
func TestCountRightEdge(t *testing.T) {
	grid := NewGrid(4, 0, 3)
	actual := countAliveNeighbours(grid, 1, 3)
	expected := uint(1)
	if actual != expected {
		t.Errorf("Expected %d but got %d!\n", expected, actual)
	}
	grid = NewGrid(4, 0, 3, 2, 3)
	actual = countAliveNeighbours(grid, 1, 3)
	expected = uint(2)
	if actual != expected {
		t.Errorf("Expected %d but got %d!\n", expected, actual)
	}
	grid = NewGrid(4, 0, 3, 2, 3, 0, 2)
	actual = countAliveNeighbours(grid, 1, 3)
	expected = uint(3)
	if actual != expected {
		t.Errorf("Expected %d but got %d!\n", expected, actual)
	}
	grid = NewGrid(4, 0, 3, 2, 3, 0, 2, 1, 2)
	actual = countAliveNeighbours(grid, 1, 3)
	expected = uint(4)
	if actual != expected {
		t.Errorf("Expected %d but got %d!\n", expected, actual)
	}
	grid = NewGrid(4, 0, 3, 2, 3, 0, 2, 1, 2, 2, 2)
	actual = countAliveNeighbours(grid, 1, 3)
	expected = uint(5)
	if actual != expected {
		t.Errorf("Expected %d but got %d!\n", expected, actual)
	}
}
func TestCountMiddleCell(t *testing.T) {
	grid := NewGrid(4, 0, 0)
	actual := countAliveNeighbours(grid, 1, 1)
	expected := uint(1)
	if actual != expected {
		t.Errorf("Expected %d but got %d!\n", expected, actual)
	}
	grid = NewGrid(4, 0, 0, 0, 1)
	actual = countAliveNeighbours(grid, 1, 1)
	expected = uint(2)
	if actual != expected {
		t.Errorf("Expected %d but got %d!\n", expected, actual)
	}
	grid = NewGrid(4, 0, 0, 0, 1, 0, 2)
	actual = countAliveNeighbours(grid, 1, 1)
	expected = uint(3)
	if actual != expected {
		t.Errorf("Expected %d but got %d!\n", expected, actual)
	}
	grid = NewGrid(4, 0, 0, 0, 1, 0, 2, 1, 0)
	actual = countAliveNeighbours(grid, 1, 1)
	expected = uint(4)
	if actual != expected {
		t.Errorf("Expected %d but got %d!\n", expected, actual)
	}
	grid = NewGrid(4, 0, 0, 0, 1, 0, 2, 1, 0, 1, 2)
	actual = countAliveNeighbours(grid, 1, 1)
	expected = uint(5)
	if actual != expected {
		t.Errorf("Expected %d but got %d!\n", expected, actual)
	}
	grid = NewGrid(4, 0, 0, 0, 1, 0, 2, 1, 0, 1, 2, 2, 0)
	actual = countAliveNeighbours(grid, 1, 1)
	expected = uint(6)
	if actual != expected {
		t.Errorf("Expected %d but got %d!\n", expected, actual)
	}
	grid = NewGrid(4, 0, 0, 0, 1, 0, 2, 1, 0, 1, 2, 2, 0, 2, 1)
	actual = countAliveNeighbours(grid, 1, 1)
	expected = uint(7)
	if actual != expected {
		t.Errorf("Expected %d but got %d!\n", expected, actual)
	}
	grid = NewGrid(4, 0, 0, 0, 1, 0, 2, 1, 0, 1, 2, 2, 0, 2, 1, 2, 2)
	actual = countAliveNeighbours(grid, 1, 1)
	expected = uint(8)
	if actual != expected {
		t.Errorf("Expected %d but got %d!\n", expected, actual)
	}
}
func TestRule1(t *testing.T) { // 	Any live cell with fewer than two live neighbors dies (underpopulation).
	grid := NewGrid(4, 1, 1, 0, 0)
	actualNewGrid := runGeneration(grid)
	expectedNewGrid := NewGrid(4)
	if !reflect.DeepEqual(actualNewGrid, expectedNewGrid) {
		t.Errorf("Expected %v but got %v!\n", expectedNewGrid, actualNewGrid)
	}
}
func TestRule2(t *testing.T) { // Any live cell with two or three live neighbors lives on.
	grid := NewGrid(4, 1, 1, 0, 0, 2, 0, 2, 1)
	actualNewGrid := runGeneration(grid)
	expectedNewGrid := NewGrid(4, 1, 1, 2, 0, 2, 1)
	if !reflect.DeepEqual(actualNewGrid, expectedNewGrid) {
		t.Errorf("Expected %v but got %v!\n", expectedNewGrid, actualNewGrid)
	}
}
func TestRule3(t *testing.T) { // Any live cell with more than three live neighbors dies (overpopulation).
	grid := NewGrid(4, 1, 1, 0, 0, 2, 0, 2, 1, 2, 2)
	actualNewGrid := runGeneration(grid)
	expectedNewGrid := NewGrid(4, 2, 0, 2, 1, 2, 2)
	if !reflect.DeepEqual(actualNewGrid, expectedNewGrid) {
		t.Errorf("Expected %v but got %v!\n", expectedNewGrid, actualNewGrid)
	}
}
func TestRule4(t *testing.T) {
	grid := NewGrid(4, 1, 1, 0, 0, 2, 0, 2, 1, 2, 2)
	actualNewGrid := runGeneration(grid)
	expectedNewGrid := NewGrid(4, 2, 0, 2, 1, 2, 2, 1, 2, 3, 1)
	if !reflect.DeepEqual(actualNewGrid, expectedNewGrid) {
		t.Errorf("Expected %v but got %v!\n", expectedNewGrid, actualNewGrid)
	}
}
