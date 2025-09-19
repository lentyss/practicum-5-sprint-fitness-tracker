package personaldata

import "fmt"

type Personal struct {
	Name   string  // Имя пользователя
	Weight float64 // Вес пользователя в кг
	Height float64 // Рост пользователя в метрах
}

func (p Personal) Print() {
	fmt.Printf("Имя: %s\nВес: %.1f\nРост: %.2f", p.Name, p.Weight, p.Height)
}
