package spentcalories

import (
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

	newData := strings.Split(data, ",")
	if len(newData) != 3 {
		return 0, "неизвестно", 0, fmt.Errorf("elements in slice is not equal 3")
	}

	steps, err := strconv.Atoi(newData[0])
	if err != nil {
		return 0, "неизвестно", 0, fmt.Errorf("conversion error: %w", err)
	}
	if steps <= 0 {
		return 0, "неизвестно", 0, fmt.Errorf("steps must be more 0")
	}

	ty := newData[1]

	duration, err := time.ParseDuration(newData[2])
	if duration <= 0 {
		return 0, "неизвестно", 0, fmt.Errorf("time must be more 0")
	}
	if err != nil {
		return 0, "неизвестно", 0, fmt.Errorf("conversion error: %w", err)
	}

	return steps, ty, duration, nil
}

func distance(steps int, height float64) float64 {

	stepLength := height * stepLengthCoefficient

	return (stepLength * float64(steps)) / float64(mInKm)

}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {

	if duration <= 0 {
		return 0
	}

	return distance(steps, height) / duration.Hours()
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if steps <= 0 {
		return 0, fmt.Errorf("steps must be more 0")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("weigh must be more 0")
	}
	if height <= 0 {
		return 0, fmt.Errorf("height must be more 0")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("time must be more 0")
	}

	return (weight * meanSpeed(steps, height, duration) * float64(duration.Minutes())) / float64(minInH), nil

}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if steps <= 0 {
		return 0, fmt.Errorf("steps must be more 0")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("weigh must be more 0")
	}
	if height <= 0 {
		return 0, fmt.Errorf("height must be more 0")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("time must be more 0")
	}

	return ((weight * meanSpeed(steps, height, duration) * float64(duration.Minutes())) / minInH) * walkingCaloriesCoefficient, nil

}

func TrainingInfo(data string, weight, height float64) (string, error) {

	steps, ty, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}

	speed := meanSpeed(steps, height, duration)

	var calories float64
	switch ty {
	case "Ходьба":

		calories, err = WalkingSpentCalories(steps, weight, height, duration)
	case "Бег":

		calories, err = RunningSpentCalories(steps, weight, height, duration)
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}

	result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		ty, duration.Hours(), distance(steps, height), speed, calories)

	return result, nil
}
