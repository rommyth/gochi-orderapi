package main

import (
	"context"
	"fmt"
	"gochi-microservices/application"
	"os"
	"os/signal"
)

func main() {
	fmt.Println("Running Server...")

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	cfg := application.LoadConfig()

	app := application.New(cfg)
	if err := app.Start(ctx); err != nil {
		panic(err)
	}
}
