package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	sp "github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	// TODO: добавить поля
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	slice := strings.Split(datastring, ",")
	if len(slice) != 2 {
		return fmt.Errorf("invalid format: define parameter 2 received %d", len(slice))
	}
	steps, err := strconv.Atoi(slice[0])
	if err != nil {
		return fmt.Errorf("invalid number format: %w", err)
	}
	if steps <= 0 {
		return fmt.Errorf("количество шагов должно быть положительным, получено %d", steps)
	}
	ds.Steps = steps

	duration, err := time.ParseDuration(slice[1])
	if err != nil || duration <= 0 {
		return fmt.Errorf("неверная продолжительность: %s", slice[1])
	}
	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	if ds.Steps <= 0 {
		return "", fmt.Errorf("количество шагов должно быть положительным")
	}
	if ds.Duration <= 0 {
		return "", fmt.Errorf("продолжительность должна быть положительной")
	}
	if ds.Weight <= 0 {
		return "", fmt.Errorf("вес должен быть положительным")
	}
	if ds.Height <= 0 {
		return "", fmt.Errorf("рост должен быть положительным")
	}
	distance := sp.Distance(ds.Steps, ds.Height)
	calories, err := sp.RunningSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}
	message := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps, distance, calories/2)
	return message, nil
}
