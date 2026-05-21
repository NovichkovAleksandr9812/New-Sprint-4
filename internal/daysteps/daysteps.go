package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"log"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	arrStrings := strings.Split(data, ",")

	if len(arrStrings) != 2 {
		return 0, 0, errors.New("не верное кол-во значений")
	}
		steps, err := strconv.Atoi(arrStrings[0])
		if err != nil {
			log.Println(err)
			return 0, 0, err
		}
		if steps <= 0 {
			return 0, 0, errors.New("не верное значение")
		}
		t, err := time.ParseDuration(arrStrings[1])
		if err != nil {
			log.Println(err)
			return 0, 0, err
		}
		if t <= 0 {
			return 0, 0, errors.New("не верное значение")
		}
		return steps, t, nil
}

func DayActionInfo(data string, weight, height float64) string {
	step, t, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		fmt.Println(err)
		return ""
	}
		distance := float64(step) * stepLength / float64(mInKm)
		calories, err := spentcalories.WalkingSpentCalories(step, weight, height, t)
		if err != nil {
			log.Println(err)
			return ""
		}
		return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", step, distance, calories)
}
