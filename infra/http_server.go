package infra

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/healthcheck"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

type HTTPServerConfig struct {
	Debug      bool
	Protocol   string
	Host       string
	Port       string
	ApiPrefix  string
	ApiVersion string
	LogEnable  bool
}

func NewHttpServer() (*fiber.App, error) {
	f := fiber.New()
	f.Use(cors.New())

	f.Use(recover.New())
	f.Use(healthcheck.New())

	return f, nil
}
