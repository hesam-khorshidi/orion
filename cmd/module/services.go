package module

import (
	sharedinbound "orion/internal/shared/core/port/inbound"
	errorsrv "orion/internal/shared/core/service/errors"
	logsrv "orion/internal/shared/core/service/log"

	"go.uber.org/fx"
)

var ServicesModule = fx.Module("services",
	fx.Provide(
		fx.Annotate(logsrv.New, fx.As(new(sharedinbound.LogService))),
		fx.Annotate(errorsrv.New, fx.As(new(sharedinbound.ErrorService))),
	),
)
