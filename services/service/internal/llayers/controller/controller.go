package controller

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/Part001-R/service/internal/llayers/controller/handler"
	"github.com/Part001-R/service/internal/utils/flags"
	"github.com/go-chi/chi/v5"
)

// Функционал контроллера, для запуска в go рутине.
//
// Параметры:
//
// flags - флаги.
// cntr - контроллер.
// chErr - канал передачи ошибки.
func Run(flags flags.Flags, cntr *handler.Controller, chErr chan error) {

	cr := chi.NewRouter()

	if err := routers(cr, cntr); err != nil {
		chErr <- fmt.Errorf("функция routers вернула ошибку: <%w>", err)
	}

	if err := srvRun(cr, flags); err != nil {
		chErr <- fmt.Errorf("функция srvRun вернула ошибку: <%w>", err)
	}
}

// Конфигурирование роутера. Возвращается ошибка.
//
// cr - роутер.
// cntr - контроллер.
func routers(cr *chi.Mux, cntr *handler.Controller) error {

	// Проверка аргументов
	if cr == nil {
		return errors.New("в аргументе cr нет указателя")
	}

	// Для аутентифицированных пользователей
	cr.Group(func(r chi.Router) {
		r.Use(cntr.AuthorizationMiddleware)
		r.Use(cntr.EncodingMiddleware)

		//...

	})

	// Приём новго сообщения
	cr.Post("/message", cntr.RecieveNewMessage)

	return nil
}

// Функция запуска сервера. Возвращает ошибку.
//
// Параметры:
//
// cr - роутер.
// flags - флаги.
func srvRun(cr *chi.Mux, flags flags.Flags) error {

	// Проверка аргументов
	if cr == nil {
		return errors.New("в аргументе cr нет указателя")
	}
	if flags.RunAddress == "" {
		return errors.New("в аргументе flags.RunAddress нет значения")
	}

	// Запуск
	srv := &http.Server{
		Addr:    flags.RunAddress,
		Handler: cr,
	}

	err := srv.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {

	}
	return fmt.Errorf("ошибка сервера: <%w>", err)
}
