// Package spentcalories предоставляет функции для расчета параметров тренировки:
// пройденной дистанции, средней скорости и потраченных калорий.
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

var (
	// ErrInvalidFormat возвращается при неверном формате входных данных
	ErrInvalidFormat = errors.New("input should be in format 'count,training_type,duration'")
	// ErrInvalidCount возвращается при невалидном количестве шагов
	ErrInvalidCount = errors.New("count must be a positive integer")
	// ErrInvalidDuration возвращается при невалидной продолжительности
	ErrInvalidDuration = errors.New("duration must be a valid time.Duration (e.g., '3h50m', '0h50m')")
	// ErrInvalidParams возвращается при невалидных параметрах веса/роста
	ErrInvalidParams = errors.New("weight and height must be positive values")
	// ErrInvalidTraining возвращается при неизвестном типе тренировки
	ErrInvalidTraining = errors.New("неизвестный тип тренировки")
)

// parseTraining парсит строку с данными о тренировке.
//
// Параметры:
//   - data: строка формата "количество_шагов,тип_тренировки,продолжительность"
//
// Возвращаемые значения:
//   - int: количество шагов
//   - string: тип тренировки
//   - time.Duration: продолжительность
//   - error: ошибка парсинга или nil при успехе
func parseTraining(data string) (int, string, time.Duration, error) {
	parsedString := strings.Split(data, ",")
	if len(parsedString) != 3 {
		return 0, "", 0, fmt.Errorf("%w: got %d parts", ErrInvalidFormat, len(parsedString))
	}

	parsedCount, err := strconv.Atoi(parsedString[0])
	if err != nil {
		return 0, "", 0, fmt.Errorf("%w: %v", ErrInvalidCount, err)
	}
	if parsedCount <= 0 {
		return 0, "", 0, fmt.Errorf("%w: got %d", ErrInvalidCount, parsedCount)
	}

	parsedDuration, err := time.ParseDuration(parsedString[2])
	if err != nil {
		return 0, "", 0, fmt.Errorf("%w: %v", ErrInvalidDuration, err)
	}
	if parsedDuration.Seconds() <= 0 {
		return 0, "", 0, fmt.Errorf("%w: %v", ErrInvalidDuration, err)
	}

	return parsedCount, parsedString[1], parsedDuration, nil
}

// distance рассчитывает пройденную дистанцию в километрах.
//
// Параметры:
//   - steps: количество шагов
//   - height: рост пользователя в метрах
//
// Возвращаемое значение:
//   - float64: дистанция в км
func distance(steps int, height float64) float64 {
	stepHeight := height * stepLengthCoefficient
	stepsDistance := float64(steps) * stepHeight

	return stepsDistance / mInKm
}

// meanSpeed рассчитывает среднюю скорость в км/ч.
//
// Параметры:
//   - steps: количество шагов
//   - height: рост пользователя в метрах
//   - duration: продолжительность тренировки
//
// Возвращаемое значение:
//   - float64: скорость в км/ч
func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}

	return distance(steps, height) / duration.Hours()
}

// RunningSpentCalories рассчитывает количество потраченных калорий при беге.
//
// Параметры:
//   - steps: количество шагов
//   - weight: вес пользователя в кг
//   - height: рост пользователя в м
//   - duration: продолжительность тренировки
//
// Возвращаемые значения:
//   - float64: количество калорий
//   - error: ошибка если параметры некорректны
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration.Seconds() <= 0 {
		return 0, ErrInvalidParams
	}

	avgSpeed := meanSpeed(steps, height, duration)
	calories := (weight * avgSpeed * duration.Minutes()) / minInH

	return calories, nil
}

// WalkingSpentCalories рассчитывает количество потраченных калорий при ходьбе.
//
// Параметры аналогичны RunningSpentCalories.
//
// Возвращаемые значения:
//   - float64: количество калорий (умноженное на walkingCaloriesCoefficient)
//   - error: ошибка если параметры некорректны
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	calories, err := RunningSpentCalories(steps, weight, height, duration)
	if err != nil {
		return 0, err
	}

	return calories * walkingCaloriesCoefficient, nil
}

// TrainingInfo формирует отчет о тренировке.
//
// Параметры:
//   - data: строка формата "количество,тип,продолжительность"
//   - weight: вес пользователя в кг
//   - height: рост пользователя в м
//
// Возвращаемые значения:
//   - string: форматированная строка с результатами
//   - error: ошибка если данные некорректны
//
// Пример результата:
//
//	Тип тренировки: ходьба
//	Длительность: 1.50 ч.
//	Дистанция: 3.25 км.
//	Скорость: 2.17 км/ч
//	Сожгли калорий: 215.50
func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, trainingType, trainTime, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}

	var calories float64
	var calcErr error

	trainingDistance := distance(steps, height)
	avgSpeed := meanSpeed(steps, height, trainTime)

	switch strings.ToLower(trainingType) {
	case "ходьба":
		calories, calcErr = WalkingSpentCalories(steps, weight, height, trainTime)
	case "бег":
		calories, calcErr = RunningSpentCalories(steps, weight, height, trainTime)
	default:
		return "", ErrInvalidTraining
	}

	if calcErr != nil {
		return "", calcErr
	}

	return fmt.Sprintf(
		"Тип тренировки: %s\n"+
			"Длительность: %.2f ч.\n"+
			"Дистанция: %.2f км.\n"+
			"Скорость: %.2f км/ч\n"+
			"Сожгли калорий: %.2f\n",
		trainingType,
		trainTime.Hours(),
		trainingDistance,
		avgSpeed,
		calories), nil
}