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

func NewDownCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "down",
		Short: "Roll back migrations",
		Long:  "Roll back migrations.",
		Run: func(cmd *cobra.Command, _ []string) {
			cfg, err := config.LoadConfig(".env")
			if err != nil {
				log.Printf("failed to load config: %v", err)
				os.Exit(1)
			}

			if err := migrator.RunWithMigrator(cmd.Context(), *cfg, down); err != nil {
				log.Fatalf("migration down error: %v", err)
			}
			log.Println("migration down done ✅")
		},
	}
}

func down(ctx context.Context, m *migrate.Migrator) error {
	if err := m.Lock(ctx); err != nil {
		return errors.Wrap(err, "migration lock")
	}
	defer func() { _ = m.Unlock(ctx) }()

	group, err := m.Rollback(ctx)
	if err != nil {
		return errors.Wrap(err, "error on migration rollback")
	}
	if group.IsZero() {
		log.Println("migration rollback group is zero")
		return nil
	}

	log.Println("rolled back to", group.ID)
	return nil
}
