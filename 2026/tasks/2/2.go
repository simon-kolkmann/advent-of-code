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
	distance := 0
	current := "r"

	for _, target := range strings.Split(input[0], "") {
		distance += GetDistance(current, target)
		current = target
	}

	return strconv.Itoa(distance)
}

func (solver Solver) SolveSecond(input []string) string {
	instructions := make(map[string]int)
	for _, target := range strings.Split(input[0], "") {
		instructions[target]++
	}

	distance := 6
	current := "r"

	for len(instructions) > 0 {
		if hops, ok := instructions[current]; ok {
			distance += (hops - 1) * 6
		}

		delete(instructions, current)

		waypoints := make([]string, 0, len(instructions))
		for k := range instructions {
			waypoints = append(waypoints, k)
		}

		next, dist := GetFurthestWaypoint(current, waypoints)

		current = next
		distance += dist
	}

	return strconv.Itoa(distance)
}

func GetDistance(a, b string) int {
	sequence := []string{"r", "o", "y", "g", "b", "v"}

	cIdx := slices.Index(sequence, a)
	tIdx := slices.Index(sequence, b)

	if cIdx < tIdx {
		return tIdx - cIdx
	} else {
		return 6 - cIdx + tIdx
	}
}

func GetFurthestWaypoint(from string, candidates []string) (waypoint string, distance int) {
	for _, candidate := range candidates {
		d := GetDistance(from, candidate)
		if distance < d {
			distance = d
			waypoint = candidate
		}
	}

	return waypoint, distance
}
