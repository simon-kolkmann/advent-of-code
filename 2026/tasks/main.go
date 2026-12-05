package tasks

import (
	task_1 "simon.kolkmann.dev/advent-of-code/2026/tasks/1"
	task_2 "simon.kolkmann.dev/advent-of-code/2026/tasks/2"
	task_3 "simon.kolkmann.dev/advent-of-code/2026/tasks/3"
)

var solvers []ITaskSolver = make([]ITaskSolver, 0)

func init() {
	RegisterSolver(task_1.NewSolver())
	RegisterSolver(task_2.NewSolver())
	RegisterSolver(task_3.NewSolver())
}

func RegisterSolver(solver ITaskSolver) {
	solvers = append(solvers, solver)
}

func GetSolver(puzzle int) ITaskSolver {
	for _, solver := range solvers {
		if solver.GetPuzzleNumber() == puzzle {
			return solver
		}
	}

	return nil
}
