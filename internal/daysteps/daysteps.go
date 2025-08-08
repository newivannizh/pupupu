// Package daysteps предоставляет функциональность для обработки данных о шагах,
// расчета пройденной дистанции и потраченных калорий.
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

// Ошибки парсинга:
var (
	// ErrInvalidFormat возвращается при неверном формате входных данных
	ErrInvalidFormat = errors.New("input should be in format 'count,duration'")
	// ErrInvalidCount возвращается при невалидном количестве шагов
	ErrInvalidCount = errors.New("count must be a positive integer")
	// ErrInvalidDuration возвращается при невалидной продолжительности
	ErrInvalidDuration = errors.New("duration must be a valid time.Duration (e.g., '3h50m', '0h50m')")
)

// parsePackage парсит строку с данными о шагах и продолжительности активности.
//
// Параметры:
//   - data: строка формата "количество_шагов,продолжительность" (например "1000,1h30m")
//
// Возвращаемые значения:
//   - int: количество шагов
//   - time.Duration: продолжительность активности
//   - error: ошибка парсинга или nil при успехе
func parsePackage(data string) (int, time.Duration, error) {
	parsedString := strings.Split(data, ",")

	if len(parsedString) != 2 {
		return 0, 0, fmt.Errorf("%w: got %d parts", ErrInvalidFormat, len(parsedString))
	}

	parsedCount, err := strconv.Atoi(parsedString[0])
	if err != nil {
		return 0, 0, fmt.Errorf("%w: %v", ErrInvalidCount, err)
	}
	if parsedCount <= 0 {
		return 0, 0, fmt.Errorf("%w: got %d", ErrInvalidCount, parsedCount)
	}

	parsedDuration, err := time.ParseDuration(parsedString[1])
	if err != nil {
		return 0, 0, fmt.Errorf("%w: %v", ErrInvalidDuration, err)
	}
	if parsedDuration.Seconds() <= 0 {
		return 0, 0, fmt.Errorf("%w: %v", ErrInvalidDuration, err)
	}

	return parsedCount, parsedDuration, nil
}

// DayActionInfo формирует отчет о активности пользователя.
//
// Параметры:
//   - data: строка формата "количество шагов,продолжительность"
//   - weight: вес пользователя в кг
//   - height: рост пользователя в м
//
// Возвращаемое значение:
//   - string: форматированная строка с результатами или пустая строка при ошибке
//
// Пример результата:
//
//	Количество шагов: 792.
//	Дистанция составила 0.51 км.
//	Вы сожгли 221.33 ккал.
func DayActionInfo(data string, weight, height float64) string {
	stepCount, timeDuration, err := parsePackage(data)
	if err != nil || stepCount <= 0 {
		log.Println(err)
		return ""
	}

	distanceInMeters := float64(stepCount) * stepLength
	distanceInKm := distanceInMeters / mInKm

	calories, err := spentcalories.WalkingSpentCalories(stepCount, weight, height, timeDuration)
	if err != nil {
		return ""
	}

	return fmt.Sprintf(
		"Количество шагов: %d.\n"+
			"Дистанция составила %.2f км.\n"+
			"Вы сожгли %.2f ккал.\n",
		stepCount, distanceInKm, calories)
}