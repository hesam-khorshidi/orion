//go:build wireinject
// +build wireinject

package app

import (
	"log/slog"

	"weasel/config"
	"weasel/infra"

	"github.com/gofiber/fiber/v2"
	"github.com/google/wire"

	errorsrv "weasel/internal/shared/core/service/errors"
	jwtsrv "weasel/internal/shared/core/service/jwt"
	logsrv "weasel/internal/shared/core/service/log"

	shareddom "weasel/internal/shared/adapter/inbound/http"
	sharedinbound "weasel/internal/shared/core/port/inbound"
)

var infraSet = wire.NewSet(
	infra.NewHttpServer,
	infra.NewIDGenerator,
	infra.NewDBWithTX,
	infra.NewRedisClient,
	provideHttpDependencies,
	provideRunInTransaction,
)

var configSet = wire.NewSet(
	provideIDGeneratorConfig,
	provideHttpServerConfig,
	provideJwtServerConfig,
	provideDatabaseConfig,
	provideLoggingLevel,
)

var inboundSet = wire.NewSet()

var serviceSet = wire.NewSet(
	logsrv.New, wire.Bind(new(sharedinbound.LogService), new(*logsrv.Service)),
	errorsrv.New, wire.Bind(new(sharedinbound.ErrorService), new(*errorsrv.Service)),
	jwtsrv.New, wire.Bind(new(sharedinbound.JWTService), new(*jwtsrv.Service)),
)

var outboundSet = wire.NewSet()

func InitHttp(_ config.Config) (Http, func(), error) {
	wire.Build(infraSet, configSet, provideHttp)
	return Http{}, nil, nil
}

func provideHttpDependencies(f *fiber.App, serviceConfig infra.HTTPServerConfig, jwtConfig jwtsrv.Config) *shareddom.Dependencies {
	return &shareddom.Dependencies{
		Fiber:          f,
		Prefix:         serviceConfig.ApiPrefix + serviceConfig.ApiVersion,
		Debug:          serviceConfig.Debug,
		AuthMiddleware: shareddom.AuthorizationMiddleware(jwtConfig),
	}
}

func provideDatabaseConfig(cfg config.Config) infra.DatabaseConfig {
	return infra.DatabaseConfig{
		DatabasePort:       cfg.DatabasePort,
		DatabaseHost:       cfg.DatabaseHost,
		DatabaseName:       cfg.DatabaseName,
		DatabaseUsername:   cfg.DatabaseUsername,
		DatabasePassword:   cfg.DatabasePassword,
		DatabaseTimezone:   cfg.DatabaseTimezone,
		DatabaseSslMode:    cfg.DatabaseSSLMode,
		DatabaseLogEnabled: cfg.LoggingEnabled,
	}
}

func provideHttpServerConfig(cfg config.Config) infra.HTTPServerConfig {
	return infra.HTTPServerConfig{
		Debug:      cfg.AppEnvironment == "development",
		Protocol:   cfg.ServerProtocol,
		Host:       cfg.ServerHost,
		Port:       cfg.ServerPort,
		ApiPrefix:  cfg.ServerApiPrefix,
		ApiVersion: cfg.ServerApiVersion,
		LogEnable:  cfg.LoggingEnabled,
	}
}

func provideJwtServerConfig(cfg config.Config) jwtsrv.Config {
	return jwtsrv.Config{
		AccessTokenSecret:  cfg.AccessTokenSecret,
		RefreshTokenSecret: cfg.RefreshTokenSecret,
		AccessTokenExpiry:  cfg.AccessTokenExpiry,
		RefreshTokenExpiry: cfg.RefreshTokenExpiry,
		JWTIssuer:          cfg.JWTIssuer,
		JWTAudience:        cfg.JWTAudience,
	}
}

func provideIDGeneratorConfig(cfg config.Config) infra.IDGeneratorConfig {
	return infra.IDGeneratorConfig{
		NodeID: cfg.IdGeneratorNodeID,
	}
}

func provideLoggingLevel(cfg config.Config) slog.Level {
	switch cfg.LoggingLevel {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func provideRunInTransaction(txDB *infra.TxDB) infra.IRunInTransaction {
	return txDB.RunInTransaction
}

func provideHttp(
	server *fiber.App,
) Http {
	return newHttp(server)
}
