package database

import (
	"context"
	"database/sql"
	"log"
	"net"
	"net/url"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// Timeout ограничивает ожидание соединения и выполнение операции вместе.
func Timeout(parent context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(parent, 3*time.Second)
}

func Open(schema string) *sql.DB {
	address := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD")),
		Host:   net.JoinHostPort(os.Getenv("DB_HOST"), os.Getenv("DB_PORT")),
		Path:   "/" + os.Getenv("DB_NAME"),
	}
	options := address.Query()
	options.Set("application_name", schema)
	options.Set("search_path", schema)
	options.Set("sslmode", "disable")
	options.Set("connect_timeout", "3")
	address.RawQuery = options.Encode()
	db, err := sql.Open("pgx", address.String())
	if err != nil {
		panic(err)
	}
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(4)
	db.SetConnMaxIdleTime(5 * time.Minute)

	ctx, cancel := Timeout(context.Background())
	defer cancel()
	var role, statementTimeout, lockTimeout string
	const settings = `SELECT current_user, current_setting('statement_timeout'), current_setting('lock_timeout')`
	if err := db.QueryRowContext(ctx, settings).Scan(&role, &statementTimeout, &lockTimeout); err != nil {
		db.Close()
		panic(err)
	}
	log.Printf("PostgreSQL: роль %s, statement_timeout=%s, lock_timeout=%s", role, statementTimeout, lockTimeout)
	return db
}
