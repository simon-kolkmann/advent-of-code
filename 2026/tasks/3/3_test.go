package task_3

import (
	"testing"
)

func TestSolveFirst(t *testing.T) {
	var answer string
	solver := NewSolver()

	answer = solver.SolveFirst([]string{
		"#...#",
		".....",
		".....",
		".....",
		"#...#",
	})
	if answer != "1" {
		t.Errorf("%q should be 1", answer)
	}

	answer = solver.SolveFirst([]string{
		".#..#",
		".....",
		".....",
		".#..#",
		".....",
	})
	if answer != "1" {
		t.Errorf("%q should be 1", answer)
	}

	answer = solver.SolveFirst([]string{
		".....",
		".....",
		".##..",
		".##..",
		".....",
	})
	if answer != "1" {
		t.Errorf("%q should be 1", answer)
	}

	answer = solver.SolveFirst([]string{
		"#.###",
		".##.#",
		"##.##",
		".#.#.",
		".##.#",
	})
	if answer != "1" {
		t.Errorf("%q should be 1", answer)
	}

	answer = solver.SolveFirst([]string{
		"#..#",
		".##.",
		".##.",
		"#..#",
	})
	if answer != "2" {
		t.Errorf("%q should be 2", answer)
	}

	answer = solver.SolveFirst([]string{
		"#...#",
		".....",
		"..#.#",
		".....",
		"#.#.#",
	})
	if answer != "2" {
		t.Errorf("%q should be 2", answer)
	}

	answer = solver.SolveFirst([]string{
		"#...#..",
		".......",
		"..#...#",
		".......",
		"#...#..",
		".......",
		"..#...#",
	})
	if answer != "2" {
		t.Errorf("%q should be 2", answer)
	}

	answer = solver.SolveFirst([]string{
		".##..",
		".##.#",
		".....",
		"#.##.",
		"..##.",
	})
	if answer != "2" {
		t.Errorf("%q should be 2", answer)
	}

	answer = solver.SolveFirst([]string{
		"#.#.#",
		".....",
		"#.#.#",
		".....",
		"#.#.#",
	})
	if answer != "5" {
		t.Errorf("%q should be 5", answer)
	}

	answer = solver.SolveFirst([]string{
		"#####",
		"#####",
		"#####",
		"#####",
		"#####",
	})
	if answer != "30" {
		t.Errorf("%q should be 30", answer)
	}
}

func TestSolveSecond(t *testing.T) {
}
