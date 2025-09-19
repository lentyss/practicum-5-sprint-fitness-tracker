package spentenergy

import (
	"fmt"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

// Вычисляет количество потраченных калорий при прогулке.
// Возвращает результат в ккал и ошибку при невалидности.
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("количество шагов должно быть положительным")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("вес пользователя должен быть положительным")
	}
	if height <= 0 {
		return 0, fmt.Errorf("рост пользователя должен быть положительным")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("продолжительность должна быть положительной")
	}

	mean_speed := MeanSpeed(steps, height, duration)
	if mean_speed == 0 {
		return 0, fmt.Errorf("не удалось рассчитать среднюю скорость")
	}

	minutes := duration.Minutes()

	calories := (weight * mean_speed * minutes) / minInH * walkingCaloriesCoefficient
	return calories, nil
}

// Вычисляет количество потраченных калорий при беге.
// Возвращает результат в ккал и ошибку при невалидности.
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("количество шагов должно быть положительным")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("вес пользователя должен быть положительным")
	}
	if height <= 0 {
		return 0, fmt.Errorf("рост пользователя должен быть положительным")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("продолжительность должна быть положительной")
	}

	mean_speed := MeanSpeed(steps, height, duration)
	if mean_speed == 0 {
		return 0, fmt.Errorf("не удалось рассчитать среднюю скорость")
	}

	minutes := duration.Minutes()

	calories := (weight * mean_speed * minutes) / minInH
	return calories, nil
}

// Вычисляет среднюю скорость с шагом, ростом и временем активности.
// Возвращает в км/ч float64.
func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps <= 0 || duration <= 0 {
		return 0
	}
	dist := Distance(steps, height)

	hours := duration.Hours()
	if hours == 0 {
		return 0
	}
	return dist / float64(hours)
}

// Вычисляет дистанцию с шагом и ростом пользователя.
// Возвращает в километрах float64.
func Distance(steps int, height float64) float64 {
	length_step := height * stepLengthCoefficient
	return length_step * float64(steps) / mInKm
}
