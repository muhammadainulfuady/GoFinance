package database

import (
	"context"
	"errors"
	"fmt"

	mysqldriver "github.com/go-sql-driver/mysql"
	"github.com/golang-migrate/migrate/v4"
	migratemysql "github.com/golang-migrate/migrate/v4/database/mysql"
	"github.com/golang-migrate/migrate/v4/source/iofs"

	"gofinance/migrations"
)

// RunMigrationsUp applies all embedded SQL migrations idempotently.
// Uses NoLock=true for full compatibility with TiDB Cloud Serverless and MySQL 8.
func RunMigrationsUp(ctx context.Context, rawDSN string) error {
	parsed, err := mysqldriver.ParseDSN(rawDSN)
	if err != nil {
		return fmt.Errorf("parse migration dsn: %w", err)
	}
	parsed.MultiStatements = true

	db, err := NewMySQL(ctx, parsed.FormatDSN())
	if err != nil {
		return fmt.Errorf("connect migration mysql: %w", err)
	}
	defer func() { _ = db.Close() }()

	sourceDriver, err := iofs.New(migrations.FS, ".")
	if err != nil {
		return fmt.Errorf("open embedded migrations: %w", err)
	}

	dbDriver, err := migratemysql.WithInstance(db, &migratemysql.Config{
		NoLock: true,
	})
	if err != nil {
		return fmt.Errorf("init mysql migrate driver: %w", err)
	}

	m, err := migrate.NewWithInstance("iofs", sourceDriver, "mysql", dbDriver)
	if err != nil {
		return fmt.Errorf("create migrate instance: %w", err)
	}

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("apply up migrations: %w", err)
	}
	return nil
}
