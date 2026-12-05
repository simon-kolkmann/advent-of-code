package task_3

import (
	"strconv"
	"strings"

	"simon.kolkmann.dev/advent-of-code/2026/utils"
)

type Solver struct {
	utils.BaseSolver
}

func NewSolver() Solver {
	return Solver{
		utils.NewBaseSolver(3),
	}
}

func (solver Solver) SolveFirst(input []string) string {
	forest := make(map[int][]string)
	for i, line := range input {
		forest[i] = strings.Split(line, "")
	}

	squares := 0
	for y, row := range forest {
		for x, tile := range row {
			if tile != "#" {
				continue
			}

			// found a tree for the top-left corner of the square.
			// look to the right for another tree (top-right corner)
			for i := x + 1; i < len(row); i++ {
				tile := row[i]
				if tile != "#" {
					continue
				}

				// found top-right corner
				// calculate side length of the square
				length := i - x

				if len(forest) <= y+length {
					break
				}

				// found top corners, look down for bottom-left & bottom-right corners
				a := forest[y+length][x]
				b := forest[y+length][i]

				if a == "#" && b == "#" {
					// found a square
					squares++
				}
			}
		}
	}

	return strconv.Itoa(squares)
}

func (solver Solver) SolveSecond(input []string) string {
	return "N/A"
}
