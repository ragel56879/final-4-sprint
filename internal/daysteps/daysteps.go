package daysteps

import (
	"fmt"
	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
	"log"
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
	list := strings.Split(data, ",")
	if len(list) != 2 {
		err := fmt.Errorf("len(list) != 2")
		log.Println(err)
		return 0, 0, err
	}

	step, err := strconv.Atoi(list[0])
	if err != nil {
		log.Println(err)
		return 0, 0, fmt.Errorf("strconv.Atoi: %w", err)
	}
	if step < 1 {
		log.Println("step < 1")
		return 0, 0, fmt.Errorf("step < 1")
	}

	duration, err := time.ParseDuration(list[1])
	if err != nil {
		log.Println(err)
		return 0, 0, fmt.Errorf("time.ParseDuration: %w", err)
	}
	if duration <= 0 {
		log.Println("duration <= 0")
		return 0, 0, fmt.Errorf("duration <= 0")
	}

	return step, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	step, duration, err := parsePackage(data)
	if err != nil {
		fmt.Println("parsePackage():", err)
		return ""
	}
	if step < 1 {
		fmt.Println("step < 1")
		return ""
	}
	if duration <= 0 {
		fmt.Println("duration <= 0")
	}
	distance := float64(step) * stepLength
	distanceKm := distance / mInKm
	calories, err := spentcalories.WalkingSpentCalories(step, weight, height, duration)
	if err != nil {
		fmt.Println("WalkingSpentCalories:", err)
		return ""
	}
	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", step, distanceKm, calories)
	return result
}
