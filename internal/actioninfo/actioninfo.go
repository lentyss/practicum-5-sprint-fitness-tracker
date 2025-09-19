package actioninfo

import "fmt"

type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

// Обрабатывает слайс строк с данными.
func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {
		err := dp.Parse(data)
		if err != nil {
			fmt.Printf("Ошибка парсинга данных '%s': %v\n", data, err)
			continue // Новая итерация
		}

		info, err := dp.ActionInfo()
		if err != nil {
			fmt.Printf("Ошибка форматирования данных '%s': %v\n", data, err)
			continue // Новая итерация
		}

		fmt.Println(info)
	}
}
