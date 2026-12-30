package main

import (
	"context"

	"github.com/quinn9x/trader-monorepo/internal/app"
)

func main() {
	ctx := context.Background()

	application, err := app.NewApplication(ctx)
	if err != nil {
		panic(err)
	}

	if err = application.Run(ctx); err != nil {
		panic(err)
	}
}
