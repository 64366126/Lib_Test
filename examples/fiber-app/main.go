package main

import (
	"context"
	"log"

	obs "github.com/64366126/Lib_Test"
	obsfiber "github.com/64366126/Lib_Test/middleware/fiber"
	"github.com/gofiber/fiber/v3"
)

func main() {
	ctx := context.Background()

	cfg, err := obs.LoadConfigFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	if cfg.ServiceName == "unknown-service" {
		cfg.ServiceName = "fiber-example"
	}
	if cfg.ServiceVersion == "dev" {
		cfg.ServiceVersion = "0.1.0"
	}

	shutdown, err := obs.Init(ctx, cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if err := shutdown(context.Background()); err != nil {
			log.Printf("obs shutdown error: %v", err)
		}
	}()

	app := fiber.New()
	app.Use(obsfiber.Middleware(obsfiber.Config{
		EmitAccessLog:   cfg.EmitAccessLog,
		RequestIDHeader: cfg.RequestIDHeader,
		UserIDHeader:    cfg.UserIDHeader,
		TenantIDHeader:  cfg.TenantIDHeader,
	}))

	app.Get("/ping", func(c fiber.Ctx) error {
		ctx := c.Context()
		_, span := obs.Tracer().Start(ctx, "ping.handler")
		defer span.End()

		obs.L(ctx).Info("ping request")
		return c.SendString("pong")
	})

	app.Get("/users/:id", func(c fiber.Ctx) error {
		ctx := c.Context()
		ctx = obs.WithUserID(ctx, c.Params("id"))
		c.SetContext(ctx)

		obs.L(ctx).Info("get user")
		return c.JSON(fiber.Map{
			"id": c.Params("id"),
		})
	})

	app.Get("/context", func(c fiber.Ctx) error {
		ctx := c.Context()
		corr := obs.CorrelationFromContext(ctx)
		obs.L(ctx).Info("context snapshot")
		return c.JSON(corr)
	})

	if err := app.Listen(":8080"); err != nil {
		log.Fatal(err)
	}
}
