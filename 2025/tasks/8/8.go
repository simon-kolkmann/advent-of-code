package task_8

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"

	"github.com/google/uuid"
	"simon-lorenz.dev/advent-of-code/2025/utils"
)

type Solver struct {
	utils.BaseSolver
}

type JunctionBox struct {
	id          int
	circuit     string
	coordinates Coordinate
}

type Coordinate struct {
	x int
	y int
	z int
}

func NewSolver() Solver {
	return Solver{
		utils.NewBaseSolver(8),
	}
}

func (solver Solver) SolveFirst() string {
	lines, _ := solver.GetPuzzleInput()
	boxes := make([]*JunctionBox, 0)

	for i, line := range lines {
		xyz := regexp.MustCompile(`\d+`).FindAllString(line, -1)
		boxes = append(boxes, &JunctionBox{
			id:      i,
			circuit: uuid.NewString(),
			coordinates: Coordinate{
				x: utils.UnsafeAtoi(xyz[0]),
				y: utils.UnsafeAtoi(xyz[1]),
				z: utils.UnsafeAtoi(xyz[2]),
			},
		})
	}

	min := float64(0)

	for i := range 1000 {
		var a *JunctionBox
		var b *JunctionBox

		shortest := math.MaxFloat64

		for _, p := range boxes {
			for _, q := range boxes {
				distance := GetDistance(*p, *q)
				isLargerThanMin := distance > min
				isShortest := distance <= shortest

				if isLargerThanMin && isShortest {
					shortest = distance
					a = p
					b = q
				}
			}
		}

		min = shortest

		if a.circuit != b.circuit {
			fmt.Printf("%2v: %2v -> %2v %v -> %v (%v -> %v)\n", i+1, a.id, b.id, a.coordinates, b.coordinates, a.circuit[:5], b.circuit[:5])
			Connect(a, b, boxes)
		} else {
			fmt.Printf("%2v: %2v -x %2v %v -x %v (%v -x %v)\n", i+1, a.id, b.id, a.coordinates, b.coordinates, a.circuit[:5], b.circuit[:5])
		}

	}

	circuits := make(map[string]int)

	for _, box := range boxes {
		circuits[box.circuit]++
	}

	counts := []int{}
	for _, count := range circuits {
		counts = append(counts, count)
	}

	sort.Ints(counts)
	largestThree := counts[len(counts)-3:]
	fmt.Println(largestThree)

	return strconv.Itoa(largestThree[0] * largestThree[1] * largestThree[2])
}

func GetDistance(p, q JunctionBox) float64 {
	a := math.Pow(float64(p.coordinates.x-q.coordinates.x), 2)
	b := math.Pow(float64(p.coordinates.y-q.coordinates.y), 2)
	c := math.Pow(float64(p.coordinates.z-q.coordinates.z), 2)
	return math.Sqrt(a + b + c)

}

func Connect(a, b *JunctionBox, boxes []*JunctionBox) {
	for i := 0; i < len(boxes); i++ {
		if boxes[i].circuit == a.circuit {
			boxes[i].circuit = b.circuit
		}
	}
}
