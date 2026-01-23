package module

import (
	"log/slog"
	"orion/config"
	"orion/infra"

	"go.uber.org/fx"
)

var ConfigModule = fx.Module("config",
	fx.Provide(
		provideDatabaseConfig,
		provideHttpServerConfig,
		provideIDGeneratorConfig,
		provideLoggingLevel,
	),
)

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
