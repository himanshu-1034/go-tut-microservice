package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"github.com/himanshu-1034/go-tut-microservice/internal/application"
)

func main() {
	ctx := context.Background()

	sigCtx, stop := signal.NotifyContext(ctx, os.Interrupt)
	defer stop()

	app := application.New()

	err := app.Start(sigCtx)

	if err != nil {
		fmt.Println("App init error: ", err.Error())
	}
}
