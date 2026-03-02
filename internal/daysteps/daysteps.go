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
	info := strings.Split(data, ",")
	if len(info) != 2 {
		return 0, 0, errors.New("Количество элементов не равно 2")
	}
	num, err := strconv.Atoi(info[0])
	if err != nil {
		return 0, 0, err
	} else if num <= 0 {
		return 0, 0, errors.New("Количество шагов меньше или равно 0")
	}
	t, err := time.ParseDuration(info[1])
	if err != nil {
		return 0, 0, err
	} else if t <= 0 {
		return 0, 0, errors.New("Длительность меньше или равно 0")
	}
	return num, t, nil
}

func DayActionInfo(data string, weight, height float64) string {
	steps, t, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}
	if steps <= 0 {
		log.Println("Шаги меньше 0")
		return ""
	}
	distance := float64(steps) * stepLength / float64(mInKm)
	result, err := spentcalories.WalkingSpentCalories(steps, weight, height, t)
	if err != nil {
		log.Println(err)
		return ""
	}
	message := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distance, result)
	return message
}
