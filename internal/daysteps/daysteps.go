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
	parsedStr := strings.Split(datastring, ",")

	if len(parsedStr) != 2 {
		return fmt.Errorf("%w : String not equal 2 ", spentenergy.ErrInvalidData)
	}

	steps, err := strconv.Atoi(parsedStr[0])
	if err != nil {
		return fmt.Errorf("%w : %w", spentenergy.ErrInvalidData, err)
	}

	if steps <= 0 {
		return fmt.Errorf("%w: Steps negative or equal to zero.", spentenergy.ErrInvalidData)
	}
	ds.Steps = steps

	duration, err := time.ParseDuration(parsedStr[1])
	if err != nil {
		return fmt.Errorf("%w: %w", spentenergy.ErrInvalidData, err)
	}
	if duration <= 0 {
		return fmt.Errorf("%w: Steps negative or equal to zero.", spentenergy.ErrInvalidData)
	}
	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Height)

	burnedCalories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("%w : %w", spentenergy.ErrInvalidData, err)
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, burnedCalories), nil

}
