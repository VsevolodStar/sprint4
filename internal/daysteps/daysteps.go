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
	// TODO: реализовать функцию
	var steps int
	var dur time.Duration
	var err error

	if len(data) == 0 || !strings.Contains(data, ",") {
		log.Println("В parsePackage() пришла пустая или некорретная строка")
		return 0, 0, fmt.Errorf("Некорректные входные данные")
	}

	trackerData := strings.Split(data, ",")

	if len(trackerData) != 2 {
		return 0, 0, fmt.Errorf("Некорректная длина слайса в parsePackage(). Ожидалось 2 элемента, пришло: %d", len(trackerData))
	}

	steps, err = strconv.Atoi(trackerData[0])
	if err != nil {
		return 0, 0, fmt.Errorf("Не удалось преобразовать количество шагов в число в parsePackage(). Ошибка: %s", err)
	} else if steps <= 0 {
		log.Println(err)
		return 0, 0, fmt.Errorf("Некорректное количество шагов. Пришло: %d", steps)
	}

	dur, err = time.ParseDuration(trackerData[1])
	if err != nil {
		return 0, 0, fmt.Errorf("Не удалось преобразовать время тренировки в длительность в parsePackage(). Ошибка: %s", err)
	} else if dur <= 0 {
		log.Println(err)
		return 0, 0, fmt.Errorf("Некорретная длительность тренировки. Пришло: %d", dur)
	}

	return steps, dur, nil
}

func DayActionInfo(data string, weight, height float64) string {
	// TODO: реализовать функцию
	steps, dur, err := parsePackage(data)
	if err != nil {
		fmt.Println(err)
		return ""
	} else if steps <= 0 {
		return ""
	}

	dist := float64(steps) * stepLength / float64(mInKm)

	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, dur)
	if err != nil {
		return ""
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, dist, calories)
}
