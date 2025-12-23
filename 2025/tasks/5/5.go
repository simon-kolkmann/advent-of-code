package task_5

import (
	"strconv"
	"strings"

	"simon-lorenz.dev/advent-of-code/2025/utils"
)

type Solver struct {
	utils.BaseSolver
}

type Range struct {
	start int
	end   int
}

func (r Range) Contains(x int) bool {
	return x >= r.start && x <= r.end
}

func NewSolver() Solver {
	return Solver{
		utils.NewBaseSolver(5),
	}
}

func (solver Solver) SolveFirst() string {
	lines, _ := solver.GetPuzzleInput()

	fresh := 0
	ranges := make([]Range, 0)

	for _, line := range lines {
		if start, end, found := strings.Cut(line, "-"); found {
			ranges = append(ranges, Range{
				start: utils.UnsafeAtoi(start),
				end:   utils.UnsafeAtoi(end),
			})
		} else {
			ingredient := utils.UnsafeAtoi(line)

			for _, r := range ranges {
				if r.Contains(ingredient) {
					fresh++
					break
				}
			}
		}
	}

	return strconv.Itoa(fresh)
}
