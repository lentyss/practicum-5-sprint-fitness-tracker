package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps                 int           // Количество шагов
	Duration              time.Duration // Длительность прогулки
	personaldata.Personal               // Встроенная структура из пакета personaldata
}

// Парсит строку с данными о тренировке.
// Возвращает ошибку при невалидных данных.
func (ds *DaySteps) Parse(datastring string) (err error) {
	data := strings.Split(datastring, ",")
	if len(data) != 2 {
		return fmt.Errorf("неверное количество параметров: ожидается 2, получено %d", len(data))
	}

	// Количество шагов
	steps, err := strconv.Atoi(data[0])
	if err != nil {
		return fmt.Errorf("неверный формат количества шагов")
	}
	if steps <= 0 {
		return fmt.Errorf("количество шагов должно быть положительным")
	}
	ds.Steps = steps

	// Длительность активности
	duration, err := time.ParseDuration(data[1])
	if err != nil {
		return fmt.Errorf("неверный формат продолжительности активности")
	}
	if duration <= 0 {
		return fmt.Errorf("продолжительность активности должна быть положительной")
	}
	ds.Duration = duration

	return nil
}

// Формирует строку с информцией о тренировке.
// Возвращает: отформатированную строку с данными и ошибку при вычислениях.
func (ds DaySteps) ActionInfo() (string, error) {
	// Дистанция
	dist, err := spentenergy.Distance(ds.Steps, ds.Height)
	if err != nil {
		return "", fmt.Errorf("ошибка вычисления дистанции")
	}
	if dist <= 0 {
		return "", fmt.Errorf("некорректное значение дистанции")
	}

	// Калории
	var calories float64
	switch ds.TrainingType {
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}
	if err != nil {
		return "", fmt.Errorf("ошибка вычисления калорий")
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила: %.2f км.\nВы сожгли: %.2f ккал.\n", ds.Steps, dist, calories), nil
}
