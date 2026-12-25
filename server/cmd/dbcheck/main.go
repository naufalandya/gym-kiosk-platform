package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"gymops/server/internal/postgres"
)

func main() {
	databaseURL := os.Getenv("GYMOPS_DATABASE_URL")
	if databaseURL == "" {
		fmt.Fprintln(os.Stderr, "GYMOPS_DATABASE_URL is required")
		os.Exit(2)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	store, err := postgres.Open(ctx, databaseURL)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer store.Close()
	fmt.Println("PostgreSQL connection: OK")
}
