package database

import (
	"fmt"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

type DB struct {
	conn *sqlx.DB
}

type IDB interface {
	Migrate(command string) error
	Seed()
	GetConnection() *sqlx.DB
}

func NewPostgres(host, username, password, database, ssl string, port int) IDB {
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s search_path=public",
		host,
		port,
		username,
		password,
		database,
		ssl,
	)

	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		panic(err)
	}

	return &DB{
		conn: db,
	}
}

func (db *DB) GetConnection() *sqlx.DB {
	return db.conn
}
