package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/priyanshu334/go-blog/internal/config"
	"github.com/priyanshu334/go-blog/internal/pkg/logger"
	"github.com/priyanshu334/go-blog/internal/server"
)

func main() {
	app := fiber.New()

	server.RegisterRoute(app)
	cfg := config.Load()
	logger.Init(cfg.App.Env)
	defer logger.Log.Sync()
	go func() {
		if err := app.Listen(":" + cfg.App.Port); err != nil {
			log.Fatal("Server is not running")
		}
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	log.Println("shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := app.ShutdownWithContext(ctx); err != nil {
		log.Fatalf("server forced to shutdown: %v", err)

	}
	log.Println("server exited properly")
}
