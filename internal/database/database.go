package database

import (
	"database/sql"
	"os"
	"time"

	_ "github.com/lib/pq" // Драйвер подключается через пустой импорт
)

func Connect() (*sql.DB, error) {
	connStr := os.Getenv("DB_URL")
	if connStr == "" {
		// Формат: host=... port=... user=... password=... dbname=... sslmode=disable
		// Для локального запуска (без Docker)
		connStr = "host=localhost port=5433 user=admin password=secret dbname=shortenerdb sslmode=disable"
	}

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}

	// Проверяем соединение
	if err := db.Ping(); err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	return db, nil
}
