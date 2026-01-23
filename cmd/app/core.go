package app

import (
	"log/slog"
	"orion/cmd/module"
	"os"

	"orion/config"

	"github.com/gofiber/fiber/v2"
	"github.com/spf13/cobra"
)

type Http struct {
	httpServer *fiber.App
}

func NewStartCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "start",
		Short: "Starts orion server",
		Run: func(_ *cobra.Command, _ []string) {
			cfg, err := config.LoadConfig(".env")
			if err != nil {
				slog.Error("failed to load config", "err", err)
				os.Exit(1)
			}

			fxApp := module.NewHTTPApp(*cfg)

			fxApp.Run()
		},
	}
}
