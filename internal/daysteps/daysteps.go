package daysteps

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {

	newData := strings.Split(data, ",")

	if newData[0] == "" {
		return 0, 0, fmt.Errorf("steps are empty")
	}
	if len(newData) != 2 {
		return 0, 0, fmt.Errorf("elements in slice is not equal 2")
	}

	steps, err := strconv.Atoi(newData[0])
	if err != nil {
		return 0, 0, fmt.Errorf("conversion error: %w", err)
	}
	if steps <= 0 {
		return 0, 0, fmt.Errorf("steps must be more 0")
	}

	duration, err := time.ParseDuration(newData[1])
	if err != nil {
		return 0, 0, fmt.Errorf("conversion error: %w", err)
	}
	if duration <= 0 {
		return 0, 0, fmt.Errorf("time must be more 0")
	}

	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {

	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Println("")
		return ""
	}
	if steps <= 0 {
		log.Println("")
		return ""
	}

	distance := (float64(steps) * stepLength) / float64(mInKm)

	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		log.Println("")
		return ""
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distance, calories)

}
