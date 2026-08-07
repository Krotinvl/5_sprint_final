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
	parsedStr := strings.Split(datastring, ",")

	if len(parsedStr) != 3 {
		return fmt.Errorf("%w : Sring not equal 3 ", spentenergy.ErrInvalidData)
	}

	steps, err := strconv.Atoi(parsedStr[0])
	if err != nil {
		return fmt.Errorf("%w : %w", spentenergy.ErrInvalidData, err)
	}

	if steps <= 0 {
		return fmt.Errorf("%w: Steps negative or equal to zero.", spentenergy.ErrInvalidData)
	}
	t.Steps = steps

	t.TrainingType = parsedStr[1]

	duration, err := time.ParseDuration(parsedStr[2])
	if err != nil {
		return fmt.Errorf("%w: %w", spentenergy.ErrInvalidData, err)
	}
	if duration <= 0 {
		return fmt.Errorf("%w: Steps negative or equal to zero.", spentenergy.ErrInvalidData)
	}
	t.Duration = duration

	return nil
}

func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Height)

	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	var burnedCalories float64
	var err error
	switch t.TrainingType {
	case "Бег":
		burnedCalories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("%w: %w", spentenergy.ErrInvalidData, err)
		}

	case "Ходьба":
		burnedCalories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("%w : %w", spentenergy.ErrInvalidData, err)
		}
	default:
		return "", fmt.Errorf("%w: Unknown training type\n", spentenergy.ErrInvalidData)
	}

	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, meanSpeed, burnedCalories), nil
}
