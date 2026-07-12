package trainings

import (
	"fmt"
	"strings"
	"time"
	"errors"
	"strconv"
	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps int
	TrainingType string
	Duration time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")

	if len(parts) != 3 {
		return errors.New("неверный формат данных тренировки")
	}

	steps, err := strconv.Atoi(parts[0])

	if err != nil {
		return fmt.Errorf("ошибка преобразования шагов: %w", err)
	}

	if steps <= 0 {
		return errors.New("количество шагов должно быть больше 0")
	}

	t.Steps = steps

	t.TrainingType = strings.TrimSpace(parts[1])
	if t.TrainingType == "" {
		return errors.New("вид активности не указан")
	}

	duration, err := time.ParseDuration(strings.TrimSpace(parts[2]))
	if err != nil {
		return fmt.Errorf("ошибка преобразования продолжительности: %w", err)
	}

	if duration <= 0 {
		return errors.New("продолжительность должна быть больше 0")
	}

	t.Duration = duration

	return nil
}

func (t Training) ActionInfo() (string, error) {
	dist := spentenergy.Distance(t.Steps, t.Personal.Height)
	
	speed := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)
	
	var calories float64
	var err error
	var activity string
	
	switch t.TrainingType {
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		activity = "Бег"
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		activity = "Ходьба"
	default:
		return "", errors.New("неизвестный тип тренировки")
	}
	
	if err != nil {
		return "", err
	}
	
	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		activity, t.Duration.Hours(), dist, speed, calories), nil
}