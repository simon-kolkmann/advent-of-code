package task_1

import (
	"sort"
	"strconv"

	"simon.kolkmann.dev/advent-of-code/2026/utils"
)

type Solver struct {
	utils.BaseSolver
}

func NewSolver() Solver {
	return Solver{
		utils.NewBaseSolver(1),
	}
}

func (solver Solver) SolveFirst(input []string) string {
	ids := make(map[int]int)

	for _, id := range input {
		ids[utils.UnsafeAtoi(id)] += 1
	}

	list := NewIdCountList(ids)
	sort.Sort(sort.Reverse(list))
	result := list[0].Id * list[1].Id * list[2].Id

	return strconv.Itoa(result)
}

func (solver Solver) SolveSecond(input []string) string {
	ids := make(map[int]int)

	for _, id := range input {
		ids[utils.UnsafeAtoi(id)] += 1
	}

	list := NewIdCountList(ids)
	sort.Sort(list)
	result := list[0].Id * list[1].Id * list[2].Id

	return strconv.Itoa(result)
}

type IdCountPair struct {
	Id    int
	Count int
}

type IdList []IdCountPair

func (a IdList) Len() int           { return len(a) }
func (a IdList) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }
func (a IdList) Less(i, j int) bool { return a[i].Count < a[j].Count }
func NewIdCountList(s map[int]int) IdList {
	l := make(IdList, len(s))

	i := 0
	for k, v := range s {
		l[i] = IdCountPair{k, v}
		i++
	}

	return l
}
