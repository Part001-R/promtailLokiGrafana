package actionspg

import "database/sql"

type PostgresCong struct {
	ptrDB *sql.DB
}

type AddNewMessage interface {
	AddNewMessage(nm NewMessage) error
}

type Postgres interface {
	AddNewMessage
}

func PostgresInst(db *sql.DB) Postgres {
	return &PostgresCong{
		ptrDB: db,
	}
}
