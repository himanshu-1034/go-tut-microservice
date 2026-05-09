package main

import (
	"context"
	"fmt"

	"github.com/himanshu-1034/go-tut-microservice/internal/application"
)

func main() {
	ctx := context.Background()

	app := application.New()

	err := app.Start(ctx)

	if err != nil {
		fmt.Println("App init error: ", err.Error())
	}
}
