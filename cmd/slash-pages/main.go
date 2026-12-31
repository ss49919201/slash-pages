// Command slash-pages serves the site.
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/ss49919201/slash-pages/internal/config"
	"github.com/ss49919201/slash-pages/internal/database"
	"github.com/ss49919201/slash-pages/internal/server"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	db, err := database.Open(ctx, cfg.MySQLDSN)
	if err != nil {
		return err
	}
	defer db.Close()
	log.Print("connected to MySQL")

	return server.Run(ctx, cfg.Addr, server.Routes())
}
