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
	info := strings.Split(data, ",")
	if len(info) != 3 {
		return 0, "", 0, fmt.Errorf("Должно быть 3 элемента")
	}
	num, err := strconv.Atoi(info[0])
	if err != nil {
		return 0, "", 0, err
	}
	duration, err := time.ParseDuration(info[2])
	if err != nil {
		return 0, "", 0, err
	}
	if num <= 0 {
		return 0, "", 0, fmt.Errorf("кол-во шагов должно быть больше нуля")
	}
	if duration <= 0 {
		return 0, "", 0, fmt.Errorf("продолжительность должна быть больше нуля")
	}
	activ := info[1]
	return num, activ, duration, nil
}

func distance(steps int, height float64) float64 {
	if steps <= 0 {
		log.Println("Значение кол-ва шагов должно быть больше нуля")
		return 0.0
	}
	if height <= 0 {
		log.Println("Значение роста должно быть больше нуля")
		return 0.0
	}
	step := height * stepLengthCoefficient
	count := (float64(steps) * step) / float64(mInKm)
	return count
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps <= 0 {
		log.Println("Значение кол-ва шагов должно быть больше нуля")
		return 0.0
	}
	if height <= 0 {
		log.Println("Значение роста должно быть больше нуля")
		return 0.0
	}
	if duration <= 0 {
		log.Println("Значение продолжительности должно быть больше нуля")
		return 0.0
	}
	dist := distance(steps, height)
	speed := dist / duration.Hours()
	return speed
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	if weight <= 0 {
		return "", fmt.Errorf("Значение веса должно быть больше нуля")
	}
	if height <= 0 {
		return "", fmt.Errorf("Значение роста должно быть больше нуля")
	}
	step, activ, duration, err := parseTraining(data)

	if err != nil {
		log.Println(err)
		return "", err
	}
	if duration <= 0 {
		return "", fmt.Errorf("Продолжительность должна быть больше нуля")
	}

	var ccal float64

	switch activ {
	case "Бег":
		ccal, err = RunningSpentCalories(step, weight, height, duration)
	case "Ходьба":
		ccal, err = WalkingSpentCalories(step, weight, height, duration)
	default:
		return "", fmt.Errorf("неизвестный тип тренировки: %s", activ)
	}
	if err != nil {
		return "", err
	}

	dist := distance(step, height)
	speed := meanSpeed(step, height, duration)

	return fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		activ, duration.Hours(), dist, speed, ccal,
	), nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("количество шагов должно быть положительным")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("вес должен быть положительным")
	}
	if height <= 0 {
		return 0, fmt.Errorf("рост должен быть положительным")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("продолжительность должна быть положительной")
	}
	speed := meanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	ccal := (weight * speed * durationInMinutes) / float64(minInH)
	return ccal, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("количество шагов должно быть положительным")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("вес должен быть положительным")
	}
	if height <= 0 {
		return 0, fmt.Errorf("рост должен быть положительным")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("продолжительность должна быть положительной")
	}
	speed := meanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	ccal := (weight * speed * durationInMinutes) / float64(minInH)
	ccalCorrect := ccal * walkingCaloriesCoefficient
	return ccalCorrect, nil
}
