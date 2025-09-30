package daysteps

import (
	"errors"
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
	// TODO: реализовать функцию
	sliceData := strings.Split(data, ",")
	if len(sliceData) != 2 {
		return 0, 0, errors.New("invalid format: expected steps and duration")
	}

	steps, err := strconv.Atoi(sliceData[0])

	if err != nil {
		return 0, 0, fmt.Errorf("invalid steps value: %w", err)
	}

	if steps <= 0 {
		return 0, 0, errors.New("steps must be greater than 0")
	}

	duration, err := time.ParseDuration(sliceData[1])
	if err != nil {
		return 0, 0, fmt.Errorf("invalid duration value: %w", err)
	}
	if duration <= 0 {
		return 0, 0, errors.New("duration must be greater than 0")
	}
	return steps, duration, nil

}

func DayActionInfo(data string, weight, height float64) string {

	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Printf("invalid format: %s", err)
		return ""
	}

	if steps <= 0 {
		log.Println("steps must be greater than 0")
		return ""
	}

	distance := (stepLength * float64(steps)) / mInKm
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distance, calories)

}
