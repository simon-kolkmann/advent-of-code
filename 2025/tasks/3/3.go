package task_3

import (
	"strconv"

	"simon-lorenz.dev/advent-of-code/2025/utils"
)

type Solver struct {
	utils.BaseSolver
}

func NewSolver() Solver {
	return Solver{
		utils.NewBaseSolver(3),
	}
}

func (solver Solver) SolveFirst() string {
	lines, _ := solver.GetPuzzleInput()

	sum := 0

	for _, bank := range lines {
		sum += GetJoltage(bank, 2)
	}

	return strconv.Itoa(sum)
}

func (solver Solver) SolveSecond() string {
	lines, _ := solver.GetPuzzleInput()

	sum := 0

	for _, bank := range lines {
		sum += GetJoltage(bank, 12)
	}

	return strconv.Itoa(sum)
}

func GetJoltage(bank string, batteries int) int {
	joltage := ""
	left := 0
	right := len(bank) - batteries

	for right < len(bank) {
		haystack := bank[left : right+1]
		max, nextLeft := 0, 0

		for i, battery := range haystack {
			battery := utils.UnsafeAtoi(string(battery))
			if battery > max {
				max = battery
				nextLeft = left + i + 1
			}
		}

		left = nextLeft
		right++

		joltage += strconv.Itoa(max)
	}

	return utils.UnsafeAtoi(joltage)
}
