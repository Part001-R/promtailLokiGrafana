package handler

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/Part001-R/service/internal/llayers/service/actionssrv"
	"github.com/Part001-R/service/internal/utils/gzip"
	"github.com/Part001-R/service/internal/utils/logger"
	"go.uber.org/zap"
)

// Проверка заголовка Authorization"
func (c *Controller) AuthorizationMiddleware(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			logger.Log.Info("принят неавторизованный запрос",
				zap.String("URI", r.RequestURI),
				zap.String("метод", r.Method),
			)
			http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
			return
		}

		h.ServeHTTP(w, r)
	})
}

// Проверка кодировки запроса и отслеживание времени выполнения запроса.
func (c *Controller) EncodingMiddleware(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ow := w

		// Проверка поддерживает ли сервер запрашиваемую клиентом кодировку
		acceptEncoding := r.Header.Get("Accept-Encoding")
		found := false

		if acceptEncoding != "" {
			encodings := strings.Split(acceptEncoding, ",")

			for _, v := range encodings {
				encodingType := strings.TrimSpace(v)

				switch encodingType {
				case "gzip":
					cw := gzip.NewCompressWriter(w)
					ow = cw
					defer func() {
						if err := cw.Close(); err != nil {
							logger.Log.Error("Ошибка при закрытии cw", zap.Error(err))
						}
					}()
					found = true
				case "identity":
					found = true
				default:
				}
			}

			if !found {
				http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
				return
			}
		}

		// Проверка, как клиент закодировал переданные данные
		contentEncoding := r.Header.Get("Content-Encoding")
		found = false

		if contentEncoding != "" {
			encodings := strings.Split(contentEncoding, ",")

			for _, v := range encodings {
				encodingType := strings.TrimSpace(v)

				switch encodingType {
				case "gzip":
					cr, err := gzip.NewCompressReader(r.Body)
					if err != nil {
						logger.Log.Error("Ошибка в NewCompressReader",
							zap.Error(err),
							zap.String("method", r.Method),
							zap.String("url", r.URL.String()),
						)
						http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
						return
					}
					defer func() {
						if err := cr.Close(); err != nil {
							logger.Log.Error("Ошибка при закрытии cr", zap.Error(err))
						}
					}()
					defer func() {
						if err := r.Body.Close(); err != nil {
							logger.Log.Error("Ошибка при закрытии r.Body", zap.Error(err))
						}
					}()

					r.Body = cr
					found = true
				case "identity":
					found = true
				default:
				}
			}

			if !found {
				http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
				return
			}
		}

		// Запуск обработчика
		timeStart := time.Now()
		h.ServeHTTP(ow, r)
		duration := time.Since(timeStart)

		// Вывод в лог сводной информации по запросу
		logger.Log.Info("принят HTTP запрос",
			zap.String("URI", r.RequestURI),
			zap.String("метод", r.Method),
			zap.Duration("время выполнения запроса", duration),
		)
	})
}

// Приём нового сообщения.
func (c *Controller) RecieveNewMessage(w http.ResponseWriter, r *http.Request) {

	// Приём
	messageRx, err := RecieveNewMessage_LayerRx(r)
	if err != nil {
		switch err.Error() {
		case "400":
			http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
			return
		case "500":
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		default:

			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
	}

	logger.Log.Info("Принят запрос",
		zap.String("rout", "/message"),
		zap.Any("body", messageRx))

	// Обработка принятого сообщения
	nm, err := prepareNewMessage(messageRx)
	if err != nil {
		switch err.Error() {
		case "400":
			http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
			return
		default:

			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
	}

	// Логика
	err = c.Service.AddNewMessage(nm)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	// Ответ
	RecieveNewMessage_LayerTx(w)
}

// Функция добавляет к принятому сообщению номер из текущего времени. Возвращает сообщение и ошибку.
//
// Параметры:
//
// nm - новое сообщение.
func prepareNewMessage(nm NewMessageHTTPRx) (actionssrv.NewMessage, error) {

	// Проверка
	if nm.Source == "" {
		return actionssrv.NewMessage{}, errors.New("400")
	}
	if nm.Message == "" {
		return actionssrv.NewMessage{}, errors.New("400")
	}

	// Формирование номера по формату YYYYMMDDHHMMSSsss
	numb := createNumb()

	// Добавление номера к принятому сообщению
	var message actionssrv.NewMessage

	message.Numb = numb
	message.Source = nm.Source
	message.Message = nm.Message

	// Результат
	return message, nil
}

// Функция формирует номер по текущей дате и времени в UTC. Возвращает номер в виде строки.
func createNumb() string {

	tn := time.Now().UTC()

	return fmt.Sprintf("%d%02d%02d%02d%02d%02d%03d",
		tn.Year(),
		tn.Month(),
		tn.Day(),
		tn.Hour(),
		tn.Minute(),
		tn.Second(),
		tn.UnixMilli()%1000)
}
