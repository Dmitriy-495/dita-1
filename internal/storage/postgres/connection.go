package postgres

import (
	"context"
	"database/sql"
	"fmt"

	// Регистрируем PostgreSQL-драйвер pgx для database/sql.
	// После импорта драйвер будет доступен под именем "pgx".
	_ "github.com/jackc/pgx/v5/stdlib"
)

// Open открывает соединение с PostgreSQL и проверяет,
// что база данных действительно доступна.
//
// context позволяет ограничить время подключения и отменить операцию,
// если вызывающая сторона больше не нуждается в соединении.
func Open(ctx context.Context, dsn string) (*sql.DB, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("open PostgreSQL connection: %w", err)
	}

	// sql.Open сам по себе не устанавливает соединение.
	// PingContext проверяет фактическую доступность PostgreSQL.
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping PostgreSQL: %w", err)
	}

	return db, nil
}
