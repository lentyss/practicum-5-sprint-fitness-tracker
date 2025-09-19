package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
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

func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию
}
