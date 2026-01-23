package module

import (
	"context"
	"log/slog"
	"net"
	"orion/infra"
	shareddom "orion/internal/shared/adapter/inbound/http"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/fx"
)

var HTTPModule = fx.Module("http",
	fx.Provide(
		provideHTTPDependencies,
		provideListener,
	),

	fx.Invoke(
		registerSharedRoutes,
		startHTTPServerLifecycle,
	),
)

func provideHTTPDependencies(f *fiber.App, httpCfg infra.HTTPServerConfig) *shareddom.Dependencies {
	return &shareddom.Dependencies{
		Fiber:  f,
		Prefix: httpCfg.ApiPrefix + httpCfg.ApiVersion,
		Debug:  httpCfg.Debug,
	}
}

func provideListener(httpCfg infra.HTTPServerConfig) (net.Listener, error) {
	addr := httpCfg.Host + ":" + httpCfg.Port
	return net.Listen("tcp", addr)
}

func registerSharedRoutes(deps *shareddom.Dependencies) {

}

func startHTTPServerLifecycle(lc fx.Lifecycle, app *fiber.App, l net.Listener, httpCfg infra.HTTPServerConfig) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			slog.Info("starting HTTP server", "addr", l.Addr().String())

			go func() {
				if err := app.Listener(l); err != nil {
					slog.Error("http server terminated", "err", err)
				}
			}()

			// Optional: a small readiness delay or healthcheck could be done here.
			return nil
		},
		OnStop: func(ctx context.Context) error {
			slog.Info("stopping HTTP server")
			return app.Shutdown()
		},
	})
}
