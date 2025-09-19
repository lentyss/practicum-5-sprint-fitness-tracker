package spentenergy

import (
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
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
