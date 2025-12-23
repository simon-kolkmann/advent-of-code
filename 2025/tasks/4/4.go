package task_4

import (
	"strconv"

	"simon-lorenz.dev/advent-of-code/2025/utils"
)

type Solver struct {
	utils.BaseSolver
}

func NewSolver() Solver {
	return Solver{
		utils.NewBaseSolver(4),
	}
}

func (solver Solver) SolveFirst() string {
	lines, _ := solver.GetPuzzleInput()
	accessible := 0

	for i, line := range lines {
		var top string
		var bottom string

		if i > 0 {
			top = lines[i-1]
		}

		if i < len(lines)-1 {
			bottom = lines[i+1]
		}

		for j, position := range line {
			if string(position) != "@" {
				continue
			}

			rolls := 0
			hasLeft := j > 0
			hasRight := j < len(line)-1

			// left
			if hasLeft && string(line[j-1]) == "@" {
				rolls++
			}

			// right
			if hasRight && string(line[j+1]) == "@" {
				rolls++
			}

			// top left
			if top != "" && hasLeft && string(top[j-1]) == "@" {
				rolls++
			}

			// top middle
			if top != "" && string(top[j]) == "@" {
				rolls++
			}

			// top right
			if top != "" && hasRight && string(top[j+1]) == "@" {
				rolls++
			}

			// bottom left
			if bottom != "" && hasLeft && string(bottom[j-1]) == "@" {
				rolls++
			}

			// bottom middle
			if bottom != "" && string(bottom[j]) == "@" {
				rolls++
			}

			// bottom right
			if bottom != "" && hasRight && string(bottom[j+1]) == "@" {
				rolls++
			}

			// check if accessible
			if rolls < 4 {
				accessible++
			}
		}
	}

	return strconv.Itoa(accessible)
}
