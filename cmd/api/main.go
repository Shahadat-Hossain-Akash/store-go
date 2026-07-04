package main

import (
	"fmt"
	"log"

	"store-go/internal/adapter"
	"store-go/internal/config"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	store, err := buildStore(cfg)
	if err != nil {
		return err
	}
	defer store.Close()

	// use store here
	return nil
}

func buildStore(cfg config.Config) (adapter.Store, error) {
	return adapter.New(cfg)
}
