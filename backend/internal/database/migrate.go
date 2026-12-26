package database

import (
	"context"
	"errors"
	"fmt"
	"strings"

	mysqldriver "github.com/go-sql-driver/mysql"
	"github.com/golang-migrate/migrate/v4"
	migratemysql "github.com/golang-migrate/migrate/v4/database/mysql"
	"github.com/golang-migrate/migrate/v4/source/iofs"

	"gofinance/migrations"
)

// RunMigrationsUp applies all embedded SQL migrations idempotently.
// Uses NoLock=true and enables tidb_skip_isolation_level_check for TiDB Cloud Serverless compatibility.
func RunMigrationsUp(ctx context.Context, rawDSN string) error {
	parsed, err := mysqldriver.ParseDSN(rawDSN)
	if err != nil {
		return fmt.Errorf("parse migration dsn: %w", err)
	}
	parsed.MultiStatements = true

	// TiDB Cloud Serverless rejects golang-migrate's SERIALIZABLE transactions unless this session variable is set.
	if strings.Contains(strings.ToLower(parsed.Addr), "tidb") {
		if parsed.Params == nil {
			parsed.Params = make(map[string]string)
		}
		parsed.Params["tidb_skip_isolation_level_check"] = "1"
	}

	db, err := NewMySQL(ctx, parsed.FormatDSN())
	if err != nil {
		return fmt.Errorf("connect migration mysql: %w", err)
	}
	defer func() { _ = db.Close() }()

	// Pin migration pool to 1 connection and also attempt the session variable for custom TiDB hostnames.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	_, _ = db.ExecContext(ctx, "SET SESSION tidb_skip_isolation_level_check = 1")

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
