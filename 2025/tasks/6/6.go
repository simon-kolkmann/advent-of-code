package task_6

import (
	"regexp"
	"strconv"

	"simon-lorenz.dev/advent-of-code/2025/utils"
)

type Solver struct {
	utils.BaseSolver
}

func NewSolver() Solver {
	return Solver{
		utils.NewBaseSolver(6),
	}
}

func (solver Solver) SolveFirst() string {
	lines, _ := solver.GetPuzzleInput()

	operations := regexp.MustCompile(`[+*]+`).FindAllString(lines[len(lines)-1], -1)
	solutions := make([]int, len(operations))

	for _, line := range lines {
		segments := regexp.MustCompile(`\d+`).FindAllString(line, -1)
		if segments == nil {
			continue
		}

		for i, s := range segments {
			operation := operations[i]

			if operation == "+" {
				solutions[i] += utils.UnsafeAtoi(s)
			}

			if operation == "*" {
				if solutions[i] == 0 {
					solutions[i] += utils.UnsafeAtoi(s)
				} else {
					solutions[i] *= utils.UnsafeAtoi(s)
				}
			}
		}
	}

	sum := 0
	for _, v := range solutions {
		sum += v
	}

	return strconv.Itoa(sum)
}
