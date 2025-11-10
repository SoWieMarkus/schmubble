package main

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/SoWieMarkus/schmubble/internal/server"
)

func main() {
	ctx := context.Background()
	api, err := server.NewAPI(ctx)
	if err != nil {
		panic(fmt.Sprintf("failed to create API: %v", err))
	}
	if err := api.Start(); err != nil {
		panic(fmt.Sprintf("failed to start API: %v", err))
	}
}
