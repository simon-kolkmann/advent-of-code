package task_2

import (
	"slices"
	"strconv"
	"strings"

	"simon.kolkmann.dev/advent-of-code/2026/utils"
)

type Solver struct {
	utils.BaseSolver
}

func NewSolver() Solver {
	return Solver{
		utils.NewBaseSolver(2),
	}
}

func (solver Solver) SolveFirst(input []string) string {
	sequence := []string{"r", "o", "y", "g", "b", "v"}
	distance := 0
	current := "r"

	for _, target := range strings.Split(input[0], "") {
		cIdx := slices.Index(sequence, current)
		tIdx := slices.Index(sequence, target)

		if cIdx < tIdx {
			distance += tIdx - cIdx
		} else {
			distance += 6 - cIdx + tIdx
		}

		current = target
	}

	return strconv.Itoa(distance)
}

func (solver Solver) SolveSecond(input []string) string {
	return "N/A"
}
