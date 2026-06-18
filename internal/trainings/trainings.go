package trainings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	sp "github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	// TODO: добавить поля
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	if len(datastring) == 0 {
		return fmt.Errorf("пустая строка")
	}
	slice := strings.Split(datastring, ",")
	if len(slice) != 3 {
		return fmt.Errorf("неверный формат: ожидается 3 параметра, получено %d", len(slice))
	}
	steps, err := strconv.Atoi(slice[0])
	if err != nil || steps <= 0 {
		return fmt.Errorf("количество шагов должно быть положительным, получено %d", steps)
	}
	t.Steps = steps
	t.TrainingType = slice[1]

	duration, err := time.ParseDuration(slice[2])
	if err != nil || duration <= 0 {
		return fmt.Errorf("неверная продолжительность: %s", slice[2])
	}
	t.Duration = duration

	return nil
}

func (t Training) ActionInfo() (string, error) {
	if t.Steps <= 0 {
		return "", fmt.Errorf("количество шагов должно быть положительным")
	}
	if t.Duration <= 0 {
		return "", fmt.Errorf("продолжительность должна быть положительной")
	}
	if t.Weight <= 0 {
		return "", fmt.Errorf("вес должен быть положительным")
	}
	if t.Height <= 0 {
		return "", fmt.Errorf("рост должен быть положительным")
	}
	// TODO: реализовать функцию
	distance := sp.Distance(t.Steps, t.Height)
	meanSpeed := sp.MeanSpeed(t.Steps, t.Height, t.Duration)
	var message string

	switch t.TrainingType {
	case "Ходьба":
		calories, err := sp.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
		message = fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			t.TrainingType, t.Duration.Hours(), distance, meanSpeed, calories)
	case "Бег":
		calories, err := sp.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
		message = fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			t.TrainingType, t.Duration.Hours(), distance, meanSpeed, calories)
	default:
		return "", errors.New("неизвестный тип тренировки")
	}

	return message, nil
}
