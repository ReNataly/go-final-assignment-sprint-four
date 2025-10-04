package daysteps

import (
	"fmt"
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
	slices := strings.Split(data, ",")
	if len(slices) != 2 {
		return 0, 0, fmt.Errorf("amount of data parsePackage does not match the required:%v", len(slices))
	}

	steps, errStep := strconv.Atoi(slices[0])
	if errStep != nil {
		return 0, 0, fmt.Errorf("data type steps parsePackage does not match the required:%v", slices[0])
	}
	if steps <= 0 {
		return 0, 0, fmt.Errorf("steps parsePackage must be greater than zero:%v", steps)
	}

	period, errPeriod := time.ParseDuration(slices[1])
	if errPeriod != nil {
		return 0, 0, fmt.Errorf("time conversion error parsePackage:%v", slices[1])
	}
	if period <= 0 {
		return 0, 0, fmt.Errorf("time parsePackage must be greater than zero:%v", period)
	}

	return steps, period, nil

}

func DayActionInfo(data string, weight, height float64) string {
	// TODO: реализовать функцию
	step, time, err := parsePackage(data)
	if err != nil {
		fmt.Println(err)
		return ""
	}

	distance := stepLength * float64(step) / float64(mInKm)

	calories, err1 := spentcalories.WalkingSpentCalories(step, weight, height, time)
	if err1 != nil {
		fmt.Println(err)
		return ""
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.", step, distance, calories)
}
