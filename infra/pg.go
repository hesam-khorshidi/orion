package infra

import (
	"context"
	"database/sql"
	"fmt"
	"sync"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/extra/bundebug"
	"go.uber.org/fx"

	_ "github.com/lib/pq"
)

type DatabaseConfig struct {
	DatabasePort       int
	DatabaseName       string
	DatabaseHost       string
	DatabaseUsername   string
	DatabasePassword   string
	DatabaseTimezone   string
	DatabaseSslMode    string
	DatabaseLogEnabled bool
}

type TxDB struct {
	db      *bun.DB
	txMap   map[string]*bun.Tx
	mapLock sync.Mutex
	idLock  sync.Mutex
}

func NewDBWithTX(lc fx.Lifecycle, cfg DatabaseConfig) (*TxDB, error) {
	bunDB, err := connect(cfg)
	if err != nil {
		return nil, err
	}

	lc.Append(fx.Hook{
		OnStop: func(ctx context.Context) error {
			return bunDB.Close()
		},
	})

	txdb := &TxDB{
		db:    bunDB,
		txMap: make(map[string]*bun.Tx),
	}

	return txdb, nil
}

func NewMigrationDB(lc fx.Lifecycle, cfg DatabaseConfig) (*bun.DB, error) {
	bunDB, err := connect(cfg)
	if err != nil {
		return nil, err
	}

	lc.Append(fx.Hook{
		OnStop: func(ctx context.Context) error {
			return bunDB.Close()
		},
	})

	return bunDB, nil
}

func connect(cfg DatabaseConfig) (*bun.DB, error) {
	primaryDSN := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%d sslmode=%s TimeZone=%s",
		cfg.DatabaseHost,
		cfg.DatabaseUsername,
		cfg.DatabasePassword,
		cfg.DatabaseName,
		cfg.DatabasePort,
		cfg.DatabaseSslMode,
		cfg.DatabaseTimezone,
	)

	sqlDB, err := sql.Open("postgres", primaryDSN)
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}

	db := bun.NewDB(sqlDB, pgdialect.New())

	db.WithQueryHook(bundebug.NewQueryHook(
		bundebug.WithVerbose(cfg.DatabaseLogEnabled),
	))

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	return db, nil
}
