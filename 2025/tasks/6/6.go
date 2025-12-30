package task_6

import (
	"regexp"
	"strconv"
	"strings"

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

func (solver Solver) SolveSecond() string {
	lines, _ := solver.GetPuzzleInput()

	lineWithOperations := lines[len(lines)-1]
	operations := regexp.MustCompile(`[+*]{1}\s+`).FindAllString(lineWithOperations, -1)
	operationsIdx := regexp.MustCompile(`[+*]{1}\s+`).FindAllStringIndex(lineWithOperations, -1)
	solutions := make([]int, 0)

	for column := len(operations) - 1; column >= 0; column-- {
		operation := operations[column]
		operationIdx := operationsIdx[column]

		var width int
		if column == len(operations)-1 {
			// the rightmost operation does not have an additional trailing whitespace
			width = len(operation)
		} else {
			// every other operation has one, subtract it from the width
			width = len(operation) - 1
		}

		numbers := make([]string, 0)

		// for every character, from right to left...
		for i := width - 1; i >= 0; i-- {
			var numberTopToBottom string

			// for each line, excluding the last one with the operations...
			for j := 0; j < len(lines)-1; j++ {
				line := lines[j]

				start := operationIdx[0]
				end := start + width

				number := string(line[start:end][i])

				if number != "" {
					numberTopToBottom += number
				}

			}

			numbers = append(numbers, numberTopToBottom)
		}

		solutions = append(solutions, SolveProblem(numbers, operation))
	}

	sum := 0
	for _, v := range solutions {
		sum += v
	}

	return strconv.Itoa(sum)
}

func SolveProblem(numbers []string, operation string) int {
	operation = strings.TrimSpace(operation)
	solution := 0

	for _, number := range numbers {
		number = strings.TrimSpace(number)

		if operation == "+" {
			solution += utils.UnsafeAtoi(number)
		}

		if operation == "*" {
			if solution == 0 {
				solution += utils.UnsafeAtoi(number)
			} else {
				solution *= utils.UnsafeAtoi(number)
			}
		}
	}

	return solution
}
