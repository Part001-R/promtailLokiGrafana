package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

// RecieveNewMessage

func RecieveNewMessage_LayerRx(r *http.Request) (NewMessageHTTPRx, error) {

	// Проверка аргументов
	if r == nil {

		return NewMessageHTTPRx{}, errors.New("500")
	}

	// Чтение тела запроса
	bytesRx, err := io.ReadAll(r.Body)
	if err != nil {

		return NewMessageHTTPRx{}, errors.New("500")
	}
	defer func() {
		err := r.Body.Close()
		if err != nil {

		}
	}()

	if len(bytesRx) == 0 {

		return NewMessageHTTPRx{}, errors.New("400")
	}

	// Десериализация
	var messageRx NewMessageHTTPRx
	if err := json.Unmarshal(bytesRx, &messageRx); err != nil {

		return NewMessageHTTPRx{}, errors.New("500")
	}

	// Результат
	return messageRx, nil
}

func RecieveNewMessage_LayerTx(w http.ResponseWriter) {

	w.WriteHeader(http.StatusCreated)
}
