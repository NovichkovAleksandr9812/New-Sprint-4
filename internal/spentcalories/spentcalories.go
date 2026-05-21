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
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	arrStrings := strings.Split(data, ",")
	if len(arrStrings) != 3 {
		return 0, "", 0, errors.New("не верное количество данных")
	}
		steps, err := strconv.Atoi(arrStrings[0])
		if err != nil {
			log.Println(err)
			return 0, "", 0, err
		}
		if steps <= 0 {
			return 0, "", 0, errors.New("не верное значение")
		}
		t, err := time.ParseDuration(arrStrings[2])
		if err != nil {
			log.Println(err)
			return 0, "", 0, err
		}
		if t <= 0 {
			return 0, "", 0, errors.New("не верное значение")
		}
		return steps, arrStrings[1], t, nil
}

func distance(steps int, height float64) float64 {
	dist := height * stepLengthCoefficient * float64(steps) / float64(mInKm)
	return dist
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0.0
	}
	dist := distance(steps, height)
	hours := duration.Hours()
	return dist / hours
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, name, t, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}
	hour := t.Hours()
	dist := distance(steps, height)
	speed := meanSpeed(steps, height, t)
	var calories float64

	switch name {
	case "Ходьба":
		calories, err = WalkingSpentCalories(steps, weight, height, t)
		if err != nil {
			log.Println(err)
			return "", err
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", name, hour, dist, speed, calories), nil
	case "Бег":
		calories, err = RunningSpentCalories(steps, weight, height, t)
		if err != nil {
			log.Println(err)
			return "", err
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", name, hour, dist, speed, calories), nil
	default:
		return "", errors.New("неизвестный тип тренировки")
	}
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0.0 || height <= 0.0 || duration <= 0 {
		return 0, errors.New("не верные параметры")
	}
	speed := meanSpeed(steps, height, duration)
	minutes := duration.Minutes()
	return (weight * speed * minutes) / float64(minInH), nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0.0 || height <= 0.0 || duration <= 0 {
		return 0, errors.New("не верные параметры")
	}
	speed := meanSpeed(steps, height, duration)
	minutes := duration.Minutes()
	return (weight * speed * minutes) / float64(minInH) * walkingCaloriesCoefficient, nil
}
