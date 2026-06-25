package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")

	if len(parts) != 2 {
		return fmt.Errorf("invalid input format, expected 2 fields, got %d", len(parts))
	}

	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return fmt.Errorf("invalid steps value: %w", err)
	}
	if steps <= 0 {
		return fmt.Errorf("steps must be positive: %d", steps)
	}
	ds.Steps = steps

	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		return fmt.Errorf("invalid duration format: %w", err)
	}
	if duration <= 0 {
		return fmt.Errorf("duration must be positive: %v", duration)
	}
	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	if ds.Steps <= 0 {
		return "", fmt.Errorf("steps must be greater than 0: %d", ds.Steps)
	}
	if ds.Duration <= 0 {
		return "", fmt.Errorf("duration must be greater than 0: %v", ds.Duration)
	}
	if ds.Weight <= 0 {
		return "", fmt.Errorf("weight must be positive: %f", ds.Weight)
	}
	if ds.Height <= 0 {
		return "", fmt.Errorf("height must be positive: %f", ds.Height)
	}

	distance := spentenergy.Distance(ds.Steps, ds.Height)
	if distance <= 0 {
		return "", fmt.Errorf("calculated distance is invalid: %.2f", distance)
	}

	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("failed to calculate calories: %w", err)
	}
	if calories <= 0 {
		return "", fmt.Errorf("calculated calories are invalid: %.2f", calories)
	}

	result := fmt.Sprintf("Количество шагов: %d.\n", ds.Steps)
	result += fmt.Sprintf("Дистанция составила %.2f км.\n", distance)
	result += fmt.Sprintf("Вы сожгли %.2f ккал.\n", calories)

	return result, nil
}
