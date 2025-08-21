package sudoku

import (
	"fmt"
	"math"
)

type Sudoku struct {
	Board     [][]int
	protected [][]bool
	EdgeSize  int
}

func New(edgeSize int) *Sudoku {
	board := make([][]int, edgeSize)
	for i := range board {
		board[i] = make([]int, edgeSize)
	}
	protected := make([][]bool, edgeSize)
	for i := range protected {
		protected[i] = make([]bool, edgeSize)
	}
	return &Sudoku{Board: board, EdgeSize: edgeSize, protected: protected}
}

func (s *Sudoku) ValidateMove(row int, col int, num int) bool {
	if row < 0 || row >= s.EdgeSize || col < 0 || col >= s.EdgeSize {
		return false
	}

	for rowIdx := range s.EdgeSize {
		if s.Board[rowIdx][col] == num {
			return false
		}
	}

	for colIdx := range s.EdgeSize {
		if s.Board[row][colIdx] == num {
			return false
		}
	}

	boxSize := int(math.Sqrt(float64(s.EdgeSize)))
	boxRowStart := (row / boxSize) * boxSize
	boxColStart := (col / boxSize) * boxSize
	for row := boxRowStart; row < boxRowStart+boxSize; row++ {
		for col := boxColStart; col < boxColStart+boxSize; col++ {
			if s.Board[row][col] == num {
				return false
			}
		}
	}

	return true
}

func (s *Sudoku) Solve() bool {
	return false
}

func (s *Sudoku) GetPossibleNumberForCell(row int, col int) []int {
	if row < 0 || row >= s.EdgeSize || col < 0 || col >= s.EdgeSize {
		return nil
	}

	var possible []int
	for num := 1; num <= s.EdgeSize; num++ {
		if s.ValidateMove(row, col, num) {
			possible = append(possible, num)
		}
	}
	return possible
}

func (s *Sudoku) EmptyCell(row int, col int) bool {
	if row < 0 || row >= s.EdgeSize || col < 0 || col >= s.EdgeSize || s.protected[row][col] {
		return false
	}

	s.Board[row][col] = 0
	return true
}

func (s *Sudoku) SetCell(row int, col int, num int, protected bool) error {
	if row < 0 || row >= s.EdgeSize || col < 0 || col >= s.EdgeSize {
		return fmt.Errorf("invalid cell position")
	}
	if num < 1 || num > s.EdgeSize {
		return fmt.Errorf("invalid number")
	}

	s.Board[row][col] = num
	s.protected[row][col] = protected
	return nil
}

func (s *Sudoku) GetCell(row int, col int) (int, error) {
	if row < 0 || row >= s.EdgeSize || col < 0 || col >= s.EdgeSize {
		return -1, fmt.Errorf("invalid cell position")
	}

	return s.Board[row][col], nil
}

func (s *Sudoku) ToString() string {
	st := ""
	for _, row := range s.Board {
		for _, col := range row {
			st += fmt.Sprintf("%d ", col)
		}
		st += "\n"
	}
	return st
}
