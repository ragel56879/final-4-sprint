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
	list := strings.Split(data, ",")
	fmt.Println(list)
	if len(list) != 3 {
		err := fmt.Errorf("len(list) != 3")
		log.Println(err)
		return 0, "", 0, err
	}
	step, err := strconv.Atoi(list[0])
	if err != nil {
		return 0, "", 0, err
	}
	if step < 1 {
		return 0, "", 0, fmt.Errorf("step < 1")
	}

	duration, err := time.ParseDuration(list[2])
	if err != nil {
		return 0, "", 0, err
	}
	if duration <= 0 {
		return 0, "", 0, fmt.Errorf("duration < 0")
	}
	training := list[1]
	fmt.Printf("training: %s\n", training)
	return step, training, duration, nil
}

func distance(steps int, height float64) float64 {

	stepLength := height * stepLengthCoefficient
	meters := float64(steps) * stepLength
	result := meters / mInKm
	return result
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {

	if duration <= 0 {
		return 0
	}
	dist := distance(steps, height)
	d := duration.Hours()
	averageSpeed := dist / d
	return averageSpeed
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	step, training, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}
	if step < 1 {
		log.Println(err)
		return "", fmt.Errorf("step < 1")
	}
	if duration <= 0 {
		log.Println(err)
		return "", fmt.Errorf("duration <= 0")
	}

	switch training {
	case "Бег":
		dist := distance(step, height)
		averageSpeed := meanSpeed(step, height, duration)
		calories, err := RunningSpentCalories(step, weight, height, duration)
		d := duration.Hours()
		if err != nil {
			return "", err
		}
		result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", training, d, dist, averageSpeed, calories)
		return result, nil
	case "Ходьба":
		dist := distance(step, height)
		averageSpeed := meanSpeed(step, height, duration)
		calories, err := WalkingSpentCalories(step, weight, height, duration)
		d := duration.Hours()
		if err != nil {
			return "", err
		}
		result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", training, d, dist, averageSpeed, calories)
		return result, nil
	default:
		err := fmt.Errorf("неизвестный тип тренировки")
		log.Println(err)
		return "", err
	}
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	switch {
	case steps < 1:
		return 0, fmt.Errorf("steps < 1")
	case weight <= 0:
		return 0, fmt.Errorf("weight <= 0")
	case height <= 0:
		return 0, fmt.Errorf("height <= 0")
	case duration <= 0:
		return 0, fmt.Errorf("duration <= 0")
	}
	average := meanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	calories := (weight * average * durationInMinutes) / minInH
	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	switch {
	case steps < 1:
		return 0, fmt.Errorf("steps < 1")
	case weight <= 0:
		return 0, fmt.Errorf("weight <= 0")
	case height <= 0:
		return 0, fmt.Errorf("height <= 0")
	case duration <= 0:
		return 0, fmt.Errorf("duration <= 0")
	}
	average := meanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	calories := (weight * average * durationInMinutes) / minInH
	result := calories * walkingCaloriesCoefficient
	return result, nil
}
