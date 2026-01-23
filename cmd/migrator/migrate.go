package migrator

import (
	"context"
	"embed"
	"fmt"
	"orion/cmd/module"
	"orion/config"
	"orion/infra"

	"github.com/spf13/cobra"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
	"go.uber.org/fx"
)

//go:embed migration/*.sql
var sqlMigrations embed.FS

var FXModule = fx.Module("migrator",
	module.ConfigModule,

	fx.Provide(
		infra.NewMigrationDB,
		provideMigrations,
		provideBunMigrator,
	),
)

var MigrateCommand = &cobra.Command{
	Use:   "migrate",
	Short: "manage database migrations",
}

func provideMigrations() (*migrate.Migrations, error) {
	m := migrate.NewMigrations()

	if err := m.DiscoverCaller(); err != nil {
		return nil, fmt.Errorf("discover caller migrations: %w", err)
	}
	if err := m.Discover(sqlMigrations); err != nil { // keep your existing sqlMigrations variable
		return nil, fmt.Errorf("discover sql migrations: %w", err)
	}
	return m, nil
}

func provideBunMigrator(db *bun.DB, migrations *migrate.Migrations) *migrate.Migrator {
	return migrate.NewMigrator(db, migrations, migrate.WithMarkAppliedOnSuccess(true))
}

func RunWithMigrator(ctx context.Context, cfg config.Config, action func(context.Context, *migrate.Migrator) error) error {
	var outErr error

	app := fx.New(
		fx.Supply(cfg),

		FXModule,

		fx.Invoke(func(m *migrate.Migrator) {
			outErr = action(ctx, m)
		}),
	)

	// Start/Stop ensures constructors run and resources are cleaned if you add lifecycle later.
	if err := app.Start(ctx); err != nil {
		return fmt.Errorf("start migrator app: %w", err)
	}
	_ = app.Stop(ctx)

	if outErr != nil {
		return outErr
	}
	return nil
}
