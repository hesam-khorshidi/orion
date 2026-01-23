package module

import (
	"orion/config"

	"go.uber.org/fx"
)

func NewHTTPApp(cfg config.Config) *fx.App {
	return fx.New(
		fx.Supply(cfg),
		ConfigModule,
		InfraModule,
		ServicesModule,
		HTTPModule,
	)
}
