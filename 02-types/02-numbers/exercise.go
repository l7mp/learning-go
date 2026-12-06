package calculator

import (
	"math"
	"strconv"
)

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

func percentage(x, y float64) int {
	return int(math.Round(x / y * 100))
}

func percentageString(x, y string) (int, error) {
	numerator, err := strconv.ParseFloat(x, 64)
	if err != nil {
		return 0, err
	}

	denominator, err := strconv.ParseFloat(y, 64)
	if err != nil {
		return 0, err
	}

	return percentage(numerator, denominator), nil
}
