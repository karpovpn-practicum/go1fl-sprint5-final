package trainings

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")

	if len(parts) != 3 {
		return fmt.Errorf("invalid input format, expected 3 fields, got %d", len(parts))
	}

	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return fmt.Errorf("invalid steps value: %w", err)
	}
	if steps <= 0 {
		return fmt.Errorf("steps must be positive: %d", steps)
	}
	t.Steps = steps

	t.TrainingType = parts[1]

	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		return fmt.Errorf("invalid duration format: %w", err)
	}
	if duration <= 0 {
		return fmt.Errorf("duration must be positive: %v", duration)
	}
	t.Duration = duration

	return nil
}

func (t Training) ActionInfo() (string, error) {
	if t.Steps <= 0 {
		return "", fmt.Errorf("steps must be greater than 0: %d", t.Steps)
	}
	if t.TrainingType == "" {
		return "", fmt.Errorf("training type is empty")
	}
	if t.Duration <= 0 {
		return "", fmt.Errorf("duration must be greater than 0: %v", t.Duration)
	}
	if t.Weight <= 0 {
		return "", fmt.Errorf("weight must be positive: %f", t.Weight)
	}
	if t.Height <= 0 {
		return "", fmt.Errorf("height must be positive: %f", t.Height)
	}

	distance := spentenergy.Distance(t.Steps, t.Height)
	if distance <= 0 {
		return "", fmt.Errorf("calculated distance is invalid: %.2f", distance)
	}

	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	if speed <= 0 {
		return "", fmt.Errorf("calculated speed is invalid: %.2f", speed)
	}

	durationHours := t.Duration.Hours()

	var trainingTypeName string
	var calories float64
	var err error

	switch t.TrainingType {
	case "Бег":
		trainingTypeName = "Бег"
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("failed to calculate running calories: %w", err)
		}
	case "Ходьба":
		trainingTypeName = "Ходьба"
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("failed to calculate walking calories: %w", err)
		}
	default:
		return "", fmt.Errorf("неизвестный тип тренировки: %s", t.TrainingType)
	}

	if calories <= 0 {
		return "", fmt.Errorf("calculated calories are invalid: %.2f", calories)
	}

	result := fmt.Sprintf("Тип тренировки: %s\n", trainingTypeName)
	result += fmt.Sprintf("Длительность: %.2f ч.\n", durationHours)
	result += fmt.Sprintf("Дистанция: %.2f км.\n", distance)
	result += fmt.Sprintf("Скорость: %.2f км/ч\n", speed)
	result += fmt.Sprintf("Сожгли калорий: %.2f\n", calories)

	return result, nil
}
