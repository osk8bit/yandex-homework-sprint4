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
	sliceData := strings.Split(data, ",")
	if len(sliceData) != 3 {
		return 0, "", 0, errors.New("invalid format: expected steps and duration")
	}

	steps, err := strconv.Atoi(sliceData[0])
	if err != nil {
		return 0, "", 0, fmt.Errorf("invalid steps value: %w", err)
	}
	if steps <= 0 {
		return 0, "", 0, errors.New("steps must be greater than 0")
	}

	duration, err := time.ParseDuration(sliceData[2])
	if err != nil {
		return 0, "", 0, fmt.Errorf("invalid duration value: %w", err)
	}
	if duration <= 0 {
		return 0, "", 0, errors.New("duration must be greater than 0")
	}

	activityType := sliceData[1]

	return steps, activityType, duration, nil

}

func distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	return (height * float64(stepLengthCoefficient) * float64(steps)) / mInKm

}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if duration <= 0 {
		return 0
	}
	dist := distance(steps, height)

	hours := duration.Hours()

	return dist / hours
}

func TrainingInfo(data string, weight, height float64) (string, error) {

	steps, activityType, duration, err := parseTraining(data)

	if err != nil {
		log.Println(err)
		return "", err
	}
	if weight <= 0 || height <= 0 {
		log.Println("incorrect data: weight and height must be greater than 0")
		return "", errors.New("incorrect data: weight and height must be greater than 0")
	}
	durationHours := duration.Hours()
	switch activityType {
	case "Ходьба":
		dist := distance(steps, height)
		avgSpeed := meanSpeed(steps, height, duration)
		calories, err := WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", activityType, durationHours, dist, avgSpeed, calories), nil

	case "Бег":
		dist := distance(steps, height)
		avgSpeed := meanSpeed(steps, height, duration)
		calories, err := RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", activityType, durationHours, dist, avgSpeed, calories), nil
	default:
		return "", errors.New("неизвестный тип тренировки")
	}
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("incorrect data: steps, weight, height and duration must be greater than 0")
	}
	avgSpeed := meanSpeed(steps, height, duration)

	durationInMinutes := duration.Minutes()
	return (weight * avgSpeed * durationInMinutes) / minInH, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("incorrect data: steps, weight, height and duration must be greater than 0")
	}

	avgSpeed := meanSpeed(steps, height, duration)

	durationInMinutes := duration.Minutes()

	return ((weight * avgSpeed * durationInMinutes) / minInH) * walkingCaloriesCoefficient, nil

}
