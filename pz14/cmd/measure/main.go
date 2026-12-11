package main

import (
	"context"
	"log"
	"os"
	"time"
	"tip/pz14/internal/experiment"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if err := experiment.Run(ctx, os.Getenv("DB_DSN"), os.Stdout); err != nil {
		log.Fatal(err)
	}
}
