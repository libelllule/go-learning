package http

import (
	"encoding/json"
	"errors"
	"time"
)

type CompleteDTO struct {
	Complete bool
}

// DTO - data transfer object
type TaskDTO struct {
	Title       string
	Description string
}
type ErrDTO struct {
	Message string
	Time    time.Time
}

// методы можно только к структурам применять?
func (t TaskDTO) ValidateForCreate() error {
	if t.Title == "" { // в каком случае у меня могут придти пустые строки, его постман автоматически как то дополнит до нулевых типов типа пустая строка или только специально можно передать
		return errors.New("title is empty")
	}
	if t.Description == "" {
		return errors.New("description is empty")
	}
	return nil
}

func (e ErrDTO) ToString() string {
	b, err := json.MarshalIndent(e, "", "    ") // в каком случае ошибка (1 канал 2 зацикливание)
	if err != nil {
		panic(err) // что такое panic когда кидаем
	}
	return string(b) // как работает это преобразование был же слайс , я думала в го неизменяемые переменные все

}

func NewErrDTO(message string) ErrDTO {
	return ErrDTO{
		Message: message,
		Time:    time.Now(),
	}
}
