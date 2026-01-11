package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"cloud.google.com/go/pubsub"
	"github.com/censys/scan-takehome/pkg/scanning"
	"github.com/censys/scan-takehome/pkg/storage"
)

func main() {
	projectID := flag.String("project", "test-project", "GCP Project ID")
	subscriptionID := flag.String("subscription", "scan-sub", "Pub/Sub subscription ID")
	dbPath := flag.String("db", "/data/scan_results.db", "Path to SQLite database")
	flag.Parse()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	store, err := storage.NewSQLiteStore(*dbPath)
	if err != nil {
		log.Fatalf("Failed to initialize store: %v", err)
	}
	defer store.Close()

	client, err := pubsub.NewClient(ctx, *projectID)
	if err != nil {
		log.Fatalf("Failed to create pubsub client: %v", err)
	}
	defer client.Close()

	sub := client.Subscription(*subscriptionID)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Println("Shutting down...")
		cancel()
	}()

	err = sub.Receive(ctx, func(ctx context.Context, msg *pubsub.Message) {
		if err := processMessage(ctx, store, msg.Data); err != nil {
			log.Printf("Error processing message: %v", err)
			msg.Nack()
			return
		}

		msg.Ack()
	})

	if err != nil && ctx.Err() == nil {
		log.Fatalf("Error receiving messages: %v", err)
	}
}

func processMessage(ctx context.Context, store storage.Store, data []byte) error {
	var scan scanning.Scan
	if err := json.Unmarshal(data, &scan); err != nil {
		return fmt.Errorf("failed to unmarshal scan: %w", err)
	}

	response, err := scan.ExtractResponse()
	if err != nil {
		return fmt.Errorf("failed to extract response: %w", err)
	}

	timestamp := time.Unix(scan.Timestamp, 0)
	if err := store.Upsert(ctx, scan.Ip, scan.Port, scan.Service, timestamp, response); err != nil {
		return fmt.Errorf("failed to upsert scan: %w", err)
	}

	return nil
}