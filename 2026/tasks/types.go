package tasks

type ITaskSolver interface {
	GetPuzzleNumber() int
	GetPuzzleInput() ([]string, error)
	SolveFirst(input []string) string
	SolveSecond(input []string) string
}
