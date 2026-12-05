package task_2

import (
	"testing"
)

func TestSolveFirst(t *testing.T) {
	var answer string
	solver := NewSolver()

	answer = solver.SolveFirst([]string{"roygbv"})
	if answer != "11" {
		t.Errorf("%q should be 11", answer)
	}

	answer = solver.SolveFirst([]string{"vbgyor"})
	if answer != "30" {
		t.Errorf("%q should be 30", answer)
	}

	answer = solver.SolveFirst([]string{"vvvvvv"})
	if answer != "35" {
		t.Errorf("%q should be 35", answer)
	}
}

func TestSolveSecond(t *testing.T) {
	var answer string
	solver := NewSolver()

	answer = solver.SolveSecond([]string{"rybryb"})
	if answer != "32" {
		t.Errorf("%q should be 32", answer)
	}

	answer = solver.SolveSecond([]string{"vrvbvg"})
	if answer != "33" {
		t.Errorf("%q should be 33", answer)
	}

	answer = solver.SolveSecond([]string{"groovyyoyo"})
	if answer != "55" {
		t.Errorf("%q should be 55", answer)
	}

	answer = solver.SolveSecond([]string{"roygbvroygbvroygbv"})
	if answer != "103" {
		t.Errorf("%q should be 103", answer)
	}
}
