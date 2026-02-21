package spentcalories

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	// TODO: реализовать функцию
	newData := strings.Split(data, ",")
	if len(newData) != 3 {
		return 0, "неизвестно", 0, errors.New("Ошибка в функции parseTraining, в слайсе меньше/больше 3х элементов")
	}

	steps, err := strconv.Atoi(newData[0])
	if err != nil {
		return 0, "неизвестно", 0, errors.New("Ошибка преобразования строки в число")
	}
	if steps == 0 || steps <= 0 {
		return 0, "неизвестно", 0, errors.New("количество шагов меньше или равно 0")
	}

	ty := newData[1]
	if ty != "Ходьба" && ty != "Бег" {
		return 0, "неизвестно", 0, errors.New("неизвестный тип тренировки")
	}

	duration, err := time.ParseDuration(newData[2])
	if duration <= 0 {
		return 0, "неизвестно", 0, errors.New("значение времени меньше нуля")
	}
	if err != nil {
		return 0, "неизвестно", 0, errors.New("ошибка преобразования строки в формат времени")
	}

	return steps, ty, duration, nil
}

func distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	stepLength := height * stepLengthCoefficient

	return (stepLength * float64(steps)) / float64(mInKm)

}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if duration <= 0 {
		return 0
	}

	hours := duration.Seconds() / 3600

	return distance(steps, height) / hours
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, errors.New("количество шагов должно быть больше нуля")
	}
	if weight <= 0 {
		return 0, errors.New("вес должен быть больше нуля")
	}
	if height <= 0 {
		return 0, errors.New("рост должен быть больше нуля")
	}
	if duration <= 0 {
		return 0, errors.New("продолжительность должна быть больше нуля")
	}

	durationInMinutes := duration.Seconds() / 60

	return (weight * meanSpeed(steps, height, duration) * float64(durationInMinutes)) / float64(minInH), nil

}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, errors.New("количество шагов должно быть больше нуля")
	}
	if weight <= 0 {
		return 0, errors.New("вес должен быть больше нуля")
	}
	if height <= 0 {
		return 0, errors.New("рост должен быть больше нуля")
	}
	if duration <= 0 {
		return 0, errors.New("продолжительность должна быть больше нуля")
	}

	durationInMinutes := duration.Seconds() / 60

	return ((weight * meanSpeed(steps, height, duration) * float64(durationInMinutes)) / minInH) * walkingCaloriesCoefficient, nil

}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// TODO: реализовать функцию
	steps, ty, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}

	durationInHours := duration.Seconds() / 3600
	speed := meanSpeed(steps, height, duration)

	var calories float64
	switch ty {
	case "Ходьба":

		calories, err = WalkingSpentCalories(steps, weight, height, duration)
	case "Бег":

		calories, err = RunningSpentCalories(steps, weight, height, duration)
	default:
		return "", errors.New("неизвестный тип тренировки")
	}

	result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		ty, durationInHours, distance(steps, height), speed, calories)

	return result, nil
}
