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
	//lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {

	slices := strings.Split(data, ",")
	if len(slices) != 3 {
		return 0, "", 0, fmt.Errorf("amount of data parseTraining does not match the required:%v", len(slices))
	}

	steps, errStep := strconv.Atoi(slices[0])
	if errStep != nil {
		return 0, "", 0, fmt.Errorf("data type steps parseTraining does not match the required:%v", slices[0])
	}
	if steps <= 0 {
		return 0, "", 0, fmt.Errorf("steps parseTraining must be greater than zero:%v", steps)
	}

	period, errPeriod := time.ParseDuration(slices[2])
	if errPeriod != nil {
		return 0, "", 0, fmt.Errorf("time conversion error parseTraining:%v", slices[1])
	}
	if period <= 0 {
		return 0, "", 0, fmt.Errorf("time parseTraining must be greater than zero:%v", period)
	}

	return steps, slices[1], period, nil

}

func distance(steps int, height float64) float64 {
	stepLength := stepLengthCoefficient * height
	return stepLength * float64(steps) / float64(mInKm)
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	return distance(steps, height) / (float64(duration.Minutes()) / float64(minInH))
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, typeTraining, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}
	switch typeTraining {
	case "Бег":
		period := duration.Minutes() / float64(minInH)
		distances := distance(steps, height)
		speed := meanSpeed(steps, height, duration)
		calories, errRun := RunningSpentCalories(steps, weight, height, duration)
		if errRun != nil {
			log.Println("Error:", errRun)
			return "", errRun
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", typeTraining, period, distances, speed, calories), nil

	case "Ходьба":
		period := duration.Minutes() / float64(minInH)
		distances := distance(steps, height)
		speed := meanSpeed(steps, height, duration)
		calories, errWalk := WalkingSpentCalories(steps, weight, height, duration)
		if errWalk != nil {
			log.Println("Error:", errWalk)
			return "", errWalk
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", typeTraining, period, distances, speed, calories), nil
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if steps <= 0 {
		return 0, fmt.Errorf("steps RunningSpentCalories must be greater than zero:%v", steps)
	}

	if weight <= 0 || height <= 0 {
		return 0, fmt.Errorf("data RunningSpentCalories is incorrect weight: %v, height %v", weight, height)
	}

	if duration <= 0 {
		return 0, fmt.Errorf("duration RunningSpentCalories must be greater than zero:%v", duration)
	}

	calories := meanSpeed(steps, height, duration) * weight * duration.Minutes() / float64(minInH)
	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if steps <= 0 {
		return 0, fmt.Errorf("steps WalkingSpentCalories must be greater than zero:%v", steps)
	}

	if weight <= 0 || height <= 0 {
		return 0, fmt.Errorf("data WalkingSpentCalories is incorrect weight: %v,height %v", weight, height)
	}

	if duration <= 0 {
		return 0, fmt.Errorf("duration WalkingSpentCalories must be greater than zero:%v", duration)
	}

	calories := walkingCaloriesCoefficient * meanSpeed(steps, height, duration) * weight * duration.Minutes() / float64(minInH)
	return calories, nil
}
