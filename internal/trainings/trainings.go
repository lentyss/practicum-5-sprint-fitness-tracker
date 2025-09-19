package trainings

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps                 int           // Количество шагов, проделанных за тренировку
	TrainingType          string        // Тип тренировки (бег или ходьба)
	Duration              time.Duration // Длительность тренировки
	personaldata.Personal               // Встроенная структура из пакета personaldata
}

// Парсит строку с данными о тренировке.
// Возвращает ошибку при невалидных данных.
func (t *Training) Parse(datastring string) (err error) {
	data := strings.Split(datastring, ",")
	if len(data) != 3 {
		return fmt.Errorf("неверное количество параметров: ожидается 3, получено %d", len(data))
	}

	// Количество шагов
	steps, err := strconv.Atoi(data[0])
	if err != nil {
		return fmt.Errorf("неверный формат количества шагов")
	}
	if steps <= 0 {
		return fmt.Errorf("количество шагов должно быть положительным")
	}
	t.Steps = steps

	// Тип тренировки
	if data[1] != "Бег" && data[1] != "Ходьба" {
		return fmt.Errorf("неизвестный тип тренировки")
	}
	t.TrainingType = data[1]

	// Длительность активности
	duration, err := time.ParseDuration(data[2])
	if err != nil {
		return fmt.Errorf("неверный формат продолжительности активности")
	}
	if duration <= 0 {
		return fmt.Errorf("продолжительность активности должна быть положительной")
	}
	t.Duration = duration

	return nil
}

// Формирует строку с информцией о тренировке.
// Возвращает: отформатированную строку с данными и ошибку при вычислениях.
func (t Training) ActionInfo() (string, error) {
	// Дистанция
	dist, err := spentenergy.Distance(t.Steps, t.Height)
	if err != nil {
		return "", fmt.Errorf("ошибка вычисления дистанции")
	}
	if dist <= 0 {
		return "", fmt.Errorf("некорректное значение дистанции")
	}

	// Средняя скорость
	mean_speed, err := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	if err != nil {
		return "", fmt.Errorf("ошибка вычисления средней скорости")
	}
	if mean_speed <= 0 {
		return "", fmt.Errorf("некорректное значение средней скорости")
	}

	// Калории
	var calories float64
	switch t.TrainingType {
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}
	if err != nil {
		return "", fmt.Errorf("ошибка вычисления калорий")
	}

	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration, dist, mean_speed, calories), nil
}
