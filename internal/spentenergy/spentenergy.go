package spentenergy

import (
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

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps < 0 {
		return 0, fmt.Errorf("number of steps cannot be negative: %d", steps)
	}
	if steps == 0 {
		return 0, fmt.Errorf("number of steps must be greater than 0: %d", steps)
	}
	if weight <= 0 {
		return 0, fmt.Errorf("weight must be positive: %f", weight)
	}
	if height <= 0 {
		return 0, fmt.Errorf("height must be positive: %f", height)
	}
	if duration <= 0 {
		return 0, fmt.Errorf("duration must be positive: %v", duration)
	}

	meanSpeed := MeanSpeed(steps, height, duration)

	if meanSpeed <= 0 {
		return 0, fmt.Errorf("mean speed must be greater than 0: %f", meanSpeed)
	}

	durationMinutes := duration.Minutes()
	calories := (weight * meanSpeed * durationMinutes) / minInH
	calories *= walkingCaloriesCoefficient

	return calories, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps < 0 {
		return 0, fmt.Errorf("number of steps cannot be negative: %d", steps)
	}
	if steps == 0 {
		return 0, fmt.Errorf("number of steps must be greater than 0: %d", steps)
	}
	if weight <= 0 {
		return 0, fmt.Errorf("weight must be positive: %f", weight)
	}
	if height <= 0 {
		return 0, fmt.Errorf("height must be positive: %f", height)
	}
	if duration <= 0 {
		return 0, fmt.Errorf("duration must be positive: %v", duration)
	}

	meanSpeed := MeanSpeed(steps, height, duration)

	if meanSpeed <= 0 {
		return 0, fmt.Errorf("mean speed must be greater than 0: %f", meanSpeed)
	}

	durationMinutes := duration.Minutes()
	calories := (weight * meanSpeed * durationMinutes) / minInH

	return calories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps < 0 {
		return 0.0
	}

	if duration <= 0 {
		return 0.0
	}

	if height <= 0 {
		return 0.0
	}

	distanceKm := Distance(steps, height)

	if distanceKm == 0 {
		return 0.0
	}

	durationHours := duration.Hours()
	speed := distanceKm / durationHours

	return speed
}

func Distance(steps int, height float64) float64 {
	if steps <= 0 || height <= 0 {
		return 0.0
	}

	stepLength := height * stepLengthCoefficient
	distanceM := float64(steps) * stepLength
	distanceKm := distanceM / mInKm

	return distanceKm
}
