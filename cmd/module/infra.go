package module

import (
	"orion/infra"

	"go.uber.org/fx"
)

var InfraModule = fx.Module("infra",
	fx.Provide(
		infra.NewHttpServer,
		infra.NewIDGenerator,
		infra.NewDBWithTX,
		infra.NewRedisClient,
	),
)
