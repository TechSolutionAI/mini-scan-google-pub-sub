package storage

import (
	"context"
	"time"
)

// ScanRecord represents a stored scan result
type ScanRecord struct {
	IP          string
	Port        uint32
	Service     string
	LastScanned time.Time
	Response    string
}

// Store defines the interface for storing scan results
type Store interface {
	// Upsert updates or inserts a scan record if the timestamp is newer
	Upsert(ctx context.Context, ip string, port uint32, service string, timestamp time.Time, response string) error
	
	// Close closes the store connection
	Close() error
}