package main

import (
	"log/slog"

	"orion/cmd/app"
	"orion/cmd/migrator"
	migrationrunners "orion/cmd/migrator/runners"

	"github.com/spf13/cobra"
)

func main() {
	cmd := &cobra.Command{
		Use:   "orion",
		Short: "Orion",
		Long:  ``,
	}
	cmd.AddCommand(app.NewStartCommand())

	migrator.MigrateCommand.AddCommand(migrationrunners.NewInitCommand())
	migrator.MigrateCommand.AddCommand(migrationrunners.NewUpCommand())
	migrator.MigrateCommand.AddCommand(migrationrunners.NewDownCommand())
	cmd.AddCommand(migrator.MigrateCommand)

	if err := cmd.Execute(); err != nil {
		slog.Error(err.Error())
	}
}
