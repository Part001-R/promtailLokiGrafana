package actionspg

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// Добавление сообщения
func (pg *PostgresCong) AddNewMessage(nm NewMessage) error {

	// Проверка аргументов
	if pg.ptrDB == nil {
		return errors.New("нет указателя на БД")
	}

	// Логика
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	if err := addNewMessage(pg.ptrDB, ctx, nm); err != nil {
		return fmt.Errorf("функция addNewMessage вернула ошибку: <%w>", err)
	}

	return nil
}

func addNewMessage(db *sql.DB, ctx context.Context, message NewMessage) error {

	// Проверка аргументов
	if db == nil {
		return errors.New("в аргументе db нет указателя")
	}

	// Подготовка
	q := `
	      INSERT INTO messages(m_number, m_source, m_message, m_time) 
		  VALUES($1, $2, $3, $4)`

	tn := time.Now()

	// Запрос
	result, err := db.ExecContext(ctx, q, message.Numb, message.Source, message.Message, tn)
	if err != nil {
		return fmt.Errorf("ошибка добавления нового сообщения: <%w>", err)
	}

	// Проверка количества затронутых строк
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("ошибка получения количества затронутых строк: <%w>", err)
	}
	if rowsAffected == 0 {
		return errors.New("запись не добавлена")
	}

	return nil
}
