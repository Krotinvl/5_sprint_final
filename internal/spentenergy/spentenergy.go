package spentenergy

import (
	"errors"
	"fmt"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

var (
	ErrInvalidData = errors.New("Invalid input data")
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("%w: Steps negative or equal to zero.", ErrInvalidData)
	}

	if duration <= 0 {
		return 0, fmt.Errorf("%w: Duration negative or equal to zero.", ErrInvalidData)
	}

	if height <= 0 {
		return 0, fmt.Errorf("%w: Height negative or equal to zero.", ErrInvalidData)
	}

	if weight <= 0 {
		return 0, fmt.Errorf("%w: Weight negative or equal to zero.", ErrInvalidData)
	}

	meanSpeed := MeanSpeed(steps, height, duration)

	durationInMinutes := duration.Minutes()

	burnedCalories := (weight * meanSpeed * durationInMinutes) / minInH

	burnedCaloriesInWalk := burnedCalories * walkingCaloriesCoefficient

	return burnedCaloriesInWalk, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("%w: Steps negative or equal to zero.", ErrInvalidData)
	}

	if duration <= 0 {
		return 0, fmt.Errorf("%w: Duration negative or equal to zero.", ErrInvalidData)
	}

	if height <= 0 {
		return 0, fmt.Errorf("%w: Height negative or equal to zero.", ErrInvalidData)
	}

	if weight <= 0 {
		return 0, fmt.Errorf("%w: Weight negative or equal to zero.", ErrInvalidData)
	}

	meanSpeed := MeanSpeed(steps, height, duration)

	durationInMinutes := duration.Minutes()

	burnedCalories := (weight * meanSpeed * durationInMinutes) / minInH

	return burnedCalories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}

	if steps <= 0 {
		return 0
	}

	distance := Distance(steps, height)

	meanSpeed := distance / duration.Hours()

	return meanSpeed
}

func Distance(steps int, height float64) float64 {
	lenStep := height * stepLengthCoefficient
	return (lenStep * float64(steps)) / float64(mInKm)
}
