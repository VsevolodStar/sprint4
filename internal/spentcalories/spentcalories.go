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
	// TODO: реализовать функцию
	var steps int
	var activity string
	var dur time.Duration
	var err error

	trackerData := strings.Split(data, ",")

	if len(trackerData) != 3 {
		return 0, "", 0, fmt.Errorf("Некорректная длина слайса в parseTraining(). Ожидалось 3 элемента, пришло: %d", len(trackerData))
	}

	steps, err = strconv.Atoi(trackerData[0])
	if err != nil {
		return 0, "", 0, fmt.Errorf("Не удалось преобразовать количество шагов в число в parseTraining(). Ошибка: %s", err)
	} else if steps <= 0 {
		return 0, "", 0, fmt.Errorf("Некорретное количество шагов. Пришло: %d", steps)
	}

	activity = trackerData[1]
	//if err != nil {
	//		return 0, "", 0, fmt.Errorf("Не удалось определить тип тренировки в parseTraining(). Ошибка: %s", err)
	//	}

	dur, err = time.ParseDuration(trackerData[2])
	if err != nil {
		return 0, "", 0, fmt.Errorf("Не удалось преобразовать время тренировки в длительность в parseTraining(). Ошибка: %s", err)
	} else if dur <= 0 {
		return 0, "", 0, fmt.Errorf("Некорретная длительность тренировки. Пришло: %d", dur)
	}

	return steps, activity, dur, nil
}

func distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	dist := height * stepLengthCoefficient * float64(steps) / mInKm
	return dist
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if duration <= 0 {
		return 0.0
	}

	dist := distance(steps, height)
	averageSpeed := dist / duration.Hours()
	return averageSpeed
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// TODO: реализовать функцию
	steps, activity, dur, err := parseTraining(data)
	if err != nil {
		log.Println(err)
	}

	var dist float64
	var averageSpeed float64
	var calories float64
	var err2 error

	switch activity {
	case "Бег":
		dist = distance(steps, height)
		averageSpeed = meanSpeed(steps, height, dur)
		calories, err2 = RunningSpentCalories(steps, weight, height, dur)
		if err2 != nil {
			log.Println(err2)
		}
	case "Ходьба":
		dist = distance(steps, height)
		averageSpeed = meanSpeed(steps, height, dur)
		calories, err2 = WalkingSpentCalories(steps, weight, height, dur)
		if err2 != nil {
			log.Println(err2)
		}
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}

	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", activity, dur.Hours(), dist, averageSpeed, calories), nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0.0, fmt.Errorf("Проверьте корректность параметров пользователя и тренировки. Количество шагов, вес, рост и длительность тренировки не могут быть меньше 0")
	}

	averageSpeed := meanSpeed(steps, height, duration)
	calories := (duration.Minutes() * averageSpeed * weight) / float64(minInH)
	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0.0, fmt.Errorf("Проверьте корректность параметров пользователя и тренировки. Количество шагов, вес, рост и длительность тренировки не могут быть меньше 0")
	}

	averageSpeed := meanSpeed(steps, height, duration)
	calories := (duration.Minutes() * averageSpeed * weight) / float64(minInH) * walkingCaloriesCoefficient
	return calories, nil
}
