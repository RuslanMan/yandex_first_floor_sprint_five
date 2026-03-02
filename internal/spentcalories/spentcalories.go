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
	info := strings.Split(data, ",")
	if len(info) != 3 {
		return 0, "", 0, errors.New("Количество элементов не равно 3")
	}
	num, err := strconv.Atoi(info[0])
	if err != nil {
		return 0, "", 0, err
	} else if num <= 0 {
		return 0, "", 0, errors.New("Количество шагов меньше или равно 0")
	}
	t, err := time.ParseDuration(info[2])
	if err != nil {
		return 0, "", 0, err
	} else if t <= 0 {
		return 0, "", 0, errors.New("Поодолжительность меньше или равно 0")
	}
	return num, info[1], t, nil
}

func distance(steps int, height float64) float64 {
	return float64(steps) * height * stepLengthCoefficient / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	lengh := distance(steps, height)
	return lengh / duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, vid, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}

	distanceInKm := distance(steps, height)
	speed := meanSpeed(steps, height, duration)
	var calories float64

	switch vid {
	case "Бег":
		calories, err = RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Println(err)
			return "", err
		}
	case "Ходьба":
		calories, err = WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Println(err)
			return "", err
		}
	default:
		return "", errors.New("неизвестный тип тренировки")
	}

	message := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", vid, duration.Hours(), distanceInKm, speed, calories)
	return message, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("Количество шагов равно 0")
	}
	if weight <= 0 {
		return 0, errors.New("Вес равен 0")
	}
	if height <= 0 {
		return 0, errors.New("Рост равен 0")
	}
	if duration <= 0 {
		return 0, errors.New("Длительность равно 0")
	}
	avg_speed := meanSpeed(steps, height, duration)
	return (float64(weight) * avg_speed * duration.Minutes()) / minInH, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	result, err := RunningSpentCalories(steps, weight, height, duration)
	return result * walkingCaloriesCoefficient, err
}
