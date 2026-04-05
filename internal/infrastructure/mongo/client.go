package mongo

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Config holds MongoDB connection settings
type Config struct {
	URI            string
	Database       string
	ConnectTimeout time.Duration
}

// Client wraps the mongo-driver client and database
type Client struct {
	Mongo    *mongo.Client
	Database *mongo.Database
}

// NewClient creates and initializes a MongoDB client.
func NewClient(cfg Config) (*Client, error) {
	// create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), cfg.ConnectTimeout)
	defer cancel()

	// configure client options
	clientOpts := options.Client().ApplyURI(cfg.URI)

	// connect to MongoDB
	mongoClient, err := mongo.Connect(ctx, clientOpts)
	if err != nil {
		return nil, err
	}

	// ping database to verify connection
	if err := mongoClient.Ping(ctx, nil); err != nil {
		return nil, err
	}

	// get a reference to the database
	db := mongoClient.Database(cfg.Database)

	return &Client{
		Mongo:    mongoClient,
		Database: db,
	}, nil
}

// Disconnect gracefully closes the MongoDB connection
func (c *Client) Disconnect(ctx context.Context) error {
	return c.Mongo.Disconnect(ctx)
}
