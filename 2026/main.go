package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"time"

	"simon.kolkmann.dev/advent-of-code/2026/tasks"
)

func main() {
	puzzle := getRequestedPuzzleOrExit()
	solver := tasks.GetSolver(puzzle)

	if solver != nil {
		input, _ := solver.GetPuzzleInput()
		fmt.Println("Solving Task " + strconv.Itoa(solver.GetPuzzleNumber()) + ":")

		var start time.Time
		var elapsed time.Duration
		var answer string

		start = time.Now()
		answer = solver.SolveFirst(input)
		elapsed = time.Since(start)
		fmt.Printf("First: %s (%s)\n", answer, elapsed)

		start = time.Now()
		answer = solver.SolveSecond(input)
		elapsed = time.Since(start)
		fmt.Printf("Second: %s (%s)\n", answer, elapsed)
	} else {
		fmt.Println("The requested puzzle (" + strconv.Itoa(puzzle) + ") has no solution (yet).")
	}
}

func getRequestedPuzzleOrExit() int {
	var puzzle int

	flag.IntVar(&puzzle, "p", 0, "which puzzle to solve (shorthand)")
	flag.IntVar(&puzzle, "puzzle", 0, "which puzzle to solve")
	flag.Parse()

	if puzzle < 1 || puzzle > 24 {
		fmt.Println("You didn't specify a valid --puzzle (1-24) to solve.")
		os.Exit(1)
	}

	return puzzle
}
