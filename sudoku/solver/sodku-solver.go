package solver

import (
	"sudko/sudoku"
)

func SudokuSolver(sudoku *sudoku.Sudoku) bool {
	row := 0
	col := 0
	lastDecisions := [][]int{}

	for row < sudoku.EdgeSize {
		for col < sudoku.EdgeSize {
			possibleCells := sudoku.GetPossibleNumberForCell(row, col)

			cellValue, _ := sudoku.GetCell(row, col)
			if cellValue != 0 {
				col++
				continue
			}
			if len(possibleCells) == 0 {
				lastDecisions, row, col = Backtrack(lastDecisions, row, col, sudoku)
			} else {
				sudoku.SetCell(row, col, possibleCells[0], false)

				if len(possibleCells) > 1 {
					lastDecisions = append(lastDecisions, []int{row, col, 0})
				}
			}
			col++
		}
		row++
		col = 0
	}
	return true
}

func Backtrack(lastDecisions [][]int, row int, col int, sudoku *sudoku.Sudoku) ([][]int, int, int) {
	backtrack := true
	for backtrack {
		lastDecision := lastDecisions[len(lastDecisions)-1]

		for row != lastDecision[0] || col != lastDecision[1] {
			sudoku.EmptyCell(row, col)
			row, col = DecrementWalker(sudoku, row, col)
		}

		sudoku.EmptyCell(row, col)
		lastDecisionPossibleCell := sudoku.GetPossibleNumberForCell(row, col)

		if len(lastDecisionPossibleCell) == lastDecision[2]+1 {
			lastDecisions = lastDecisions[:len(lastDecisions)-1]
		} else {
			backtrack = false

			sudoku.SetCell(row, col, lastDecisionPossibleCell[lastDecision[2]+1], false)
			lastDecision[2]++
		}
	}
	return lastDecisions, row, col
}

func DecrementWalker(sudoku *sudoku.Sudoku, row int, col int) (int, int) {
	if col > 0 {
		col--
	} else {
		row--
		col = sudoku.EdgeSize - 1
	}

	return row, col
}
