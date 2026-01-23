package runners

import (
	"context"
	"log"
	"orion/config"
	"os"

	"orion/cmd/migrator"

	"github.com/spf13/cobra"
	"github.com/uptrace/bun/migrate"
)

func NewInitCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "initialize database migrations",
		Long:  "Initialize database migration tables.",
		Run: func(cmd *cobra.Command, _ []string) {
			cfg, err := config.LoadConfig(".env")
			if err != nil {
				log.Printf("failed to load config: %v", err)
				os.Exit(1)
			}

			err = migrator.RunWithMigrator(cmd.Context(), *cfg, func(ctx context.Context, m *migrate.Migrator) error {
				return m.Init(ctx)
			})
			if err != nil {
				log.Fatalf("migration init error: %v", err)
			}
			log.Println("migration init done ✅")
		},
	}
}
