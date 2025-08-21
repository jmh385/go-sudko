package main

import (
	"fmt"
	"sudko/sudoku"
	"sudko/sudoku/solver"
)

func main() {
	s := sudoku.New(9)
	s.SetCell(0, 3, 7, true)
	s.SetCell(0, 4, 9, true)
	s.SetCell(0, 7, 5, true)

	s.SetCell(1, 0, 3, true)
	s.SetCell(1, 1, 5, true)
	s.SetCell(1, 2, 2, true)
	s.SetCell(1, 5, 8, true)
	s.SetCell(1, 7, 4, true)

	s.SetCell(2, 7, 8, true)

	s.SetCell(3, 1, 1, true)
	s.SetCell(3, 4, 7, true)
	s.SetCell(3, 8, 4, true)

	s.SetCell(4, 0, 6, true)
	s.SetCell(4, 3, 3, true)
	s.SetCell(4, 5, 1, true)
	s.SetCell(4, 8, 8, true)

	s.SetCell(5, 0, 9, true)
	s.SetCell(5, 4, 8, true)
	s.SetCell(5, 7, 1, true)

	s.SetCell(6, 1, 2, true)

	s.SetCell(7, 1, 4, true)
	s.SetCell(7, 3, 5, true)
	s.SetCell(7, 6, 8, true)
	s.SetCell(7, 7, 9, true)
	s.SetCell(7, 8, 1, true)

	s.SetCell(8, 1, 8, true)
	s.SetCell(8, 4, 3, true)
	s.SetCell(8, 5, 7, true)
	fmt.Println(s.ToString())
	solver.SudokuSolver(s)
	fmt.Println(s.ToString())

}
