package actionssrv

import (
	"errors"
	"fmt"

	"github.com/Part001-R/service/internal/llayers/adapter/postgres/actionspg"
)

// Добавление нового сообщения
func (s *ServiceConf) AddNewMessage(nm NewMessage) error {

	// Проверка
	if nm.Numb == "" {
		return errors.New("нет содержимого в numb")
	}
	if nm.Source == "" {
		return errors.New("нет содержимого в source")
	}
	if nm.Message == "" {
		return errors.New("нет содержимого в message")
	}

	// Логика
	var newMessageForAdapter actionspg.NewMessage

	newMessageForAdapter.Numb = nm.Numb
	newMessageForAdapter.Source = nm.Source
	newMessageForAdapter.Message = nm.Message

	err := s.AdptPG.AddNewMessage(newMessageForAdapter)
	if err != nil {
		return fmt.Errorf("функция AdptPG.AddNewMessage вернула ошибку: <%w>", err)
	}

	return nil
}
