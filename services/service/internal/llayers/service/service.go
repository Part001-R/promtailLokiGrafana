package service

import (
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/Part001-R/service/internal/llayers/adapter/postgres/actionspg"
	"github.com/Part001-R/service/internal/llayers/controller"
	"github.com/Part001-R/service/internal/llayers/controller/handler"
	"github.com/Part001-R/service/internal/llayers/service/actionssrv"
	"github.com/Part001-R/service/internal/utils/database"
	"github.com/Part001-R/service/internal/utils/flags"
	"github.com/Part001-R/service/internal/utils/logger"
	"go.uber.org/zap"
)

func App() error {

	// Подготовительные действия
	flags, controller, err := prepare()
	if err != nil {
		return fmt.Errorf("функция prepare вернула ошибку: <%w>", err)
	}

	// Запуск
	run(flags, controller)

	return nil
}

// Функция с реализацией подготовительных действий при запуске. Возвращает флаги, контроллер и ошибку.
func prepare() (flags.Flags, *handler.Controller, error) {

	// Флаги
	f := flags.ParseFlags()

	// Логер
	err := logger.Initialize(f.LogLevel)
	if err != nil {
		return flags.Flags{}, nil, fmt.Errorf("функия Initialize вернула ошибку: <%w>", err)
	}

	logger.Log.Debug("Флаги обработаны, инициализировван логер")

	// -----------------------
	// -------- БД -----------
	// -----------------------
	if f.DatabaseURI == "" {
		return flags.Flags{}, &handler.Controller{}, errors.New("нет содержимого в DatabaseURI")
	}
	// Подключение
	dbPtr, _, err := database.ConnectDB(f.DatabaseURI)
	if err != nil {
		return flags.Flags{}, &handler.Controller{}, fmt.Errorf("функция ConnectDB вернула ошибку: <%w>", err)
	}

	// Миграция
	if err := database.MigrationUpDB(dbPtr); err != nil {
		return flags.Flags{}, &handler.Controller{}, fmt.Errorf("функия MigrationDB вернула ошибку: <%w>", err)
	}

	logger.Log.Debug("Пройдена обработка БД")

	// -----------------------
	// ----- Экземпляры ------
	// -----------------------
	adptPG := actionspg.PostgresInst(dbPtr)

	serv := actionssrv.NewInstService(adptPG)

	contr := handler.NewInstController(serv)

	logger.Log.Debug("Подготовительные действия выполнены")

	return f, contr, nil
}

// Запуск сервисов
//
// Параметры:
//
// f - флаги.
// с - указатель на контроллер.
func run(f flags.Flags, c *handler.Controller) {

	logger.Log.Debug("Запуск сервиса")

	// Сигналы остановки
	sigSys := make(chan os.Signal, 1)
	signal.Notify(sigSys, syscall.SIGINT, syscall.SIGTERM)

	chErr := CheckReasonStop{
		ChCntrollerErr: make(chan error),
		SigSys:         make(chan os.Signal, 1),
	}

	logger.Log.Info("Запуск HTTP сервера",
		zap.String("addr", f.RunAddress))

	// Запуск HTTP сервера
	go controller.Run(f, c, chErr.ChCntrollerErr)

	// Приём сигналов на остановку
	if err := stopSignals(chErr); err != nil {
		log.Fatalf("Аварийная остановка работы. Функция stopSignals, вернула ошибку: <%v>", err)
	}
}

// Функция определяет причину остановки выполнения. Возвращается ошибка.
//
// Параметры:
//
// chStop - каналы остановки.
func stopSignals(chStop CheckReasonStop) error {

	// Проверка аргументов
	if chStop.ChCntrollerErr == nil {
		return errors.New("в аргументе data.chCntrollerErr нет указателя")
	}
	if chStop.SigSys == nil {
		return errors.New("в аргументе data.sigSys нет указателя")
	}

	// Логика
	select {
	case <-chStop.SigSys:
		return nil
	case err := <-chStop.ChCntrollerErr:
		return err
	}
}
