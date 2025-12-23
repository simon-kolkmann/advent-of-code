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

func (solver Solver) SolveSecond() string {
	lines, _ := solver.GetPuzzleInput()

	width := len(lines[0])
	height := len(lines)

	removed := make([]bool, height*width)
	removedCount := 0

	hasRemovedAtLeastOne := true
	for hasRemovedAtLeastOne {
		hasRemovedAtLeastOne = false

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
				if string(position) != "@" || removed[(height*i)+j] == true {
					continue
				}

				rolls := 0
				hasLeft := j > 0
				hasRight := j < len(line)-1

				// left
				if hasLeft && string(line[j-1]) == "@" && removed[(height*i)+(j-1)] == false {
					rolls++
				}

				// right
				if hasRight && string(line[j+1]) == "@" && removed[(height*i)+(j+1)] == false {
					rolls++
				}

				// top left
				if top != "" && hasLeft && string(top[j-1]) == "@" && removed[(height*(i-1))+(j-1)] == false {
					rolls++
				}

				// top middle
				if top != "" && string(top[j]) == "@" && removed[(height*(i-1))+(j)] == false {
					rolls++
				}

				// top right
				if top != "" && hasRight && string(top[j+1]) == "@" && removed[(height*(i-1))+(j+1)] == false {
					rolls++
				}

				// bottom left
				if bottom != "" && hasLeft && string(bottom[j-1]) == "@" && removed[(height*(i+1))+(j-1)] == false {
					rolls++
				}

				// bottom middle
				if bottom != "" && string(bottom[j]) == "@" && removed[(height*(i+1))+(j)] == false {
					rolls++
				}

				// bottom right
				if bottom != "" && hasRight && string(bottom[j+1]) == "@" && removed[(height*(i+1))+(j+1)] == false {
					rolls++
				}

				// check if removable
				if rolls < 4 {
					removed[i*height+j] = true
					removedCount++
					hasRemovedAtLeastOne = true
				}
			}
		}
	}

	return strconv.Itoa(removedCount)
}
