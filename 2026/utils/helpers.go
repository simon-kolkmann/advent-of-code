package utils

import (
	"strconv"
	"strings"
)

// Takes a string, trims all whitespace and tries to convert it into an int
// while ignoring all conversion errors.
func UnsafeAtoi(s string) int {
	num, _ := strconv.Atoi(strings.TrimSpace(s))
	return num
}

func Abs(i int) int {
	if i >= 0 {
		return i
	}

	return -i
}

func Sum[T int | string](numbers []T) int {
	total := 0

	for _, v := range numbers {
		var number int

		switch v := any(v).(type) {
		case int:
			number = v
		case string:
			number = UnsafeAtoi(v)
		}

		total += number
	}

	return total
}

func Multiply[T int | string](numbers []T) int {
	total := 0

	for _, v := range numbers {
		var number int

		switch v := any(v).(type) {
		case int:
			number = v
		case string:
			number = UnsafeAtoi(v)
		}

		if total == 0 {
			total += number
		} else {
			total *= number
		}
	}

	return total
}
