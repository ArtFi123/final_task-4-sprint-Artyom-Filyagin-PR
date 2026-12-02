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
	info := strings.Split(data, ",")
	if len(info) != 2 {
		return 0, 0, fmt.Errorf("Должно быть 2 элемента")
	}
	duration, err := time.ParseDuration(info[1])
	if err != nil {
		return 0, 0, err
	}
	if duration <= 0 {
		return 0, 0, fmt.Errorf("продолжительность должна быть больше нуля")
	}
	step, err := strconv.Atoi(info[0])
	if err != nil {
		return 0, 0, err
	}
	if step <= 0 {
		return 0, 0, fmt.Errorf("кол-во шагов должно быть больше нуля")
	}
	return step, duration, nil

}

func DayActionInfo(data string, weight, height float64) string {
	if weight <= 0 {
		log.Println("Значение веса должно быть больше нуля")
		return ""
	}
	if height <= 0 {
		log.Println("Значение роста должно быть больше нуля")
		return ""
	}
	step, duration, err := parsePackage(data)
	if err != nil {
		fmt.Println(err)
		return ""
	}
	if step <= 0 {
		log.Println("кол-во шагов должно быть больше нуля")
		return ""
	}
	if duration <= 0 {
		log.Println("продолжительность должна быть больше нуля")
		return ""
	}
	distance := float64(step) * stepLength
	distancekm := distance / mInKm
	ccal, err := spentcalories.WalkingSpentCalories(step, weight, height, duration)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		step, distancekm, ccal)
}
