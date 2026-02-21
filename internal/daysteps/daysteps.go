package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	// TODO: реализовать функцию
	newData := strings.Split(data, ",")

	if newData[0] == "" {
		return 0, 0, errors.New("Не указано количество шагов")
	}
	if len(newData) != 2 {
		return 0, 0, errors.New("Ошибка в функции parsePackage, в слайсе меньше/больше 2х элементов")
	}

	steps, err := strconv.Atoi(newData[0])
	if err != nil {
		return 0, 0, errors.New("Ошибка преобразования строки в число")
	}
	if steps == 0 || steps <= 0 {
		return 0, 0, errors.New("количество шагов меньше или равно 0")
	}

	duration, err := time.ParseDuration(newData[1])
	if err != nil {
		return 0, 0, errors.New("ошибка преобразования строки в формат времени")
	}

	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	// TODO: реализовать функцию
	steps, duration, err := parsePackage(data)
	if err != nil {
		return fmt.Sprintf("Ошибка: %v", err)
	}
	distance := (float64(steps) * stepLength) / float64(mInKm)

	calories := WalkingSpentCalories(steps, weight, height, duration)

	return fmt.Sprintf("Количество шагов: %d\nДистанция составила: %.2f км\nВы сожгли: %.2f калорий", steps, distance, calories)

}
