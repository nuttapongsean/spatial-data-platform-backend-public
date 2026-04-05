package mongo

import (
	"log"
	"time"
)

// MongoClient wraps the MongoDB client
type MongoClient struct {
	Client *Client
}

// NewRegistry initializes a MongoClient with the given URI and DB name
func NewRegistry(uri string, dbName string) (*MongoClient, error) {
	// Config for MongoDB connection
	cfg := Config{
		URI:            uri,            
		Database:       dbName,          
		ConnectTimeout: 10 * time.Second,
	}

	// Create a new MongoDB client
	client, err := NewClient(cfg)
	if err != nil {
		log.Fatalf("failed to connect mongo: %v", err)
		return nil, err
	}

	// Wrap client in MongoClient struct
	return &MongoClient{
		Client: client,
	}, nil
}