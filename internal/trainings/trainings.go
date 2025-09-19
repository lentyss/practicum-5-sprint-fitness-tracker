package trainings

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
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
		return fmt.Errorf("неверное количество параметров: ожидается 3, получено ", len(data))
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
		return fmt.Errorf("неверный тип тренировки")
	}
	t.TrainingType = data[1]

	// Длительность активности
	duration, err := time.ParseDuration(data[2])
	if err != nil || duration <= 0 {
		return fmt.Errorf("неверное формат продолжительности активности")
	}
	t.Duration = duration

	return nil
}

func (t Training) ActionInfo() (string, error) {
	// TODO: реализовать функцию
}
