package database

import (
	"database/sql"
	"fmt"
	"os"
	"strings"

	_ "github.com/lib/pq"
	"github.com/pressly/goose"
)

// Функция реализует миграцию Up БД. Возвращает ошибку.
//
// Параметры:
//
// config - конфигурация.
func MigrationUpDB(db *sql.DB) error {

	pathFilesMigration := "/app/migrations"

	// Применение миграций
	err := goose.Up(db, pathFilesMigration)
	if err != nil {

		return fmt.Errorf("ошибка UP миграции БД: <%w>", err)
	}

	return nil
}

// Функция определяет рабочую директорию. Возвращает директорию и ошибку.
func workDir() (string, error) {

	nameHeadProject := "service"

	dir, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("ошибка при определении рабочей директории: <%w>", err)
	}

	pathFull := strings.Split(dir, "/")
	startIndex := 0
	headProject := nameHeadProject

	for i, v := range pathFull {
		if v == headProject {
			startIndex = i
			break
		}
	}

	if startIndex == 0 {
		return "", fmt.Errorf("голова проекта не найдена: <%s>", headProject)
	}

	// Формирование пути относительно головы проекта
	path := strings.Join(pathFull[startIndex:], "/")

	return path, nil
}

// Функция реализует подключение к БД. Возвращает указатель на БД, функцию отключения и ошибку.
//
// Параметры:
//
// dsn - строка подключения к БД.
func ConnectDB(dsn string) (*sql.DB, func(), error) {

	// Проверка аргументов
	if dsn == "" {
		return nil, nil, fmt.Errorf("в аргументе dsn нет содержмиого")
	}

	// Подключение к БД
	db, err := sql.Open("postgres", dsn)
	if err != nil {

		return nil, nil, fmt.Errorf("ошибка подключения к БД: <%w>", err)
	}

	// Ping
	if err := db.Ping(); err != nil {

		return nil, nil, fmt.Errorf("ошибка ping БД: <%w>", err)
	}

	// Закрытие подключения к БД
	closeDB := func() {
		if err := db.Close(); err != nil {

		}
	}

	// Результат
	return db, closeDB, nil
}
