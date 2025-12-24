package task_5

import (
	"strconv"
	"strings"

	"simon-lorenz.dev/advent-of-code/2025/utils"
)

type Solver struct {
	utils.BaseSolver
}

type Overlap int

const (
	OverlapNone Overlap = iota
	OverlapLeft
	OverlapRight
	OverlapInner
	OverlapOuter
)

type Range struct {
	id      int
	start   int
	end     int
	isInner bool
}

func (r Range) Contains(x int) bool {
	return x >= r.start && x <= r.end
}

func (r Range) Size() int {
	return r.end - r.start + 1
}

func (r Range) OverlapsWith(candidate Range) (overlap Overlap, size int) {
	if candidate.start < r.start && candidate.end >= r.start && candidate.end <= r.end {
		//           | 0 | 1 | 2 | 3 | 4 |
		// r         |   | x | x | x |   |
		// candidate | x | x |   |   |   |
		return OverlapLeft, candidate.end - r.start + 1
	} else if candidate.start >= r.start && candidate.start <= r.end && candidate.end > r.end {
		//           | 0 | 1 | 2 | 3 | 4 |
		// r         |   | x | x | x |   |
		// candidate |   |   |   | x | x |
		return OverlapRight, r.end - candidate.start + 1
	} else if candidate.start >= r.start && candidate.end <= r.end {
		//           | 0 | 1 | 2 | 3 | 4 |
		// r         |   | x | x | x |   |
		// candidate |   |   | x |   |   |
		return OverlapInner, candidate.Size()
	} else if candidate.start <= r.start && candidate.end >= r.end {
		//           | 0 | 1 | 2 | 3 | 4 |
		// r         |   | x | x | x |   |
		// candidate | x | x | x | x | x |
		return OverlapOuter, r.Size()
	} else {
		return OverlapNone, 0
	}
}

func (r *Range) CutOverlap(other Range) {
	overlap, _ := r.OverlapsWith(other)

	switch overlap {
	case OverlapLeft:
		r.start = other.end + 1
	case OverlapRight:
		r.end = other.start - 1
	}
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

	for i, line := range lines {
		if start, end, found := strings.Cut(line, "-"); found {
			ranges = append(ranges, Range{
				id:    i,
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

func (solver Solver) SolveSecond() string {
	lines, _ := solver.GetPuzzleInput()

	ranges := make([]Range, 0)

	for i, line := range lines {
		if start, end, found := strings.Cut(line, "-"); found {
			ranges = append(ranges, Range{
				id:    i,
				start: utils.UnsafeAtoi(start),
				end:   utils.UnsafeAtoi(end),
			})
		} else {
			break
		}
	}

	// technically this slice does in fact contain overlapping ranges
	// (inner & outer) but idc
	nonOverlappingRanges := make([]*Range, 0)

	for _, r := range ranges {
		for _, v := range nonOverlappingRanges {
			if r.id == v.id {
				continue
			}

			overlap, _ := r.OverlapsWith(*v)

			switch overlap {
			case OverlapLeft, OverlapRight:
				r.CutOverlap(*v)
			case OverlapInner:
				v.isInner = true
			case OverlapOuter:
				r.isInner = true
			case OverlapNone:
				// noop
			}
		}

		nonOverlappingRanges = append(nonOverlappingRanges, &r)
	}

	sum := 0
	for _, r := range nonOverlappingRanges {
		if !r.isInner {
			sum += r.Size()
		}
	}

	return strconv.Itoa(sum)
}
