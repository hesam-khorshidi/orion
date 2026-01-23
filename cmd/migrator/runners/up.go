package runners

import (
	"context"
	"log"
	"orion/config"
	"os"

	"orion/cmd/migrator"

	"github.com/pkg/errors"
	"github.com/spf13/cobra"
	"github.com/uptrace/bun/migrate"
)

func NewUpCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "up",
		Short: "Update database migration",
		Long:  "Update database migration",
		Run: func(cmd *cobra.Command, _ []string) {
			cfg, err := config.LoadConfig(".env")
			if err != nil {
				log.Printf("failed to load config: %v", err)
				os.Exit(1)
			}

			if err := migrator.RunWithMigrator(cmd.Context(), *cfg, up); err != nil {
				log.Fatalf("migration up error: %v", err)
			}
			log.Println("migration up done ✅")
		},
	}
}

func up(ctx context.Context, m *migrate.Migrator) error {
	if err := m.Lock(ctx); err != nil {
		return errors.Wrap(err, "migration lock")
	}
	defer func() { _ = m.Unlock(ctx) }()

	group, err := m.Migrate(ctx)
	if err != nil {
		return errors.Wrap(err, "migrate error")
	}
	if group.IsZero() {
		return errors.New("migration group is zero")
	}
	return nil
}
