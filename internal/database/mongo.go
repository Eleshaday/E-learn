package database

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Connect initialises a MongoDB client using the provided timeout in seconds.
// If timeoutSeconds is zero or negative, a default of 15 seconds is used.
func Connect(ctx context.Context, uri string, timeoutSeconds int) (*mongo.Client, error) {
	opts := options.Client().ApplyURI(uri)

	if timeoutSeconds <= 0 {
		timeoutSeconds = 15
	}

	timeoutCtx, cancel := context.WithTimeout(ctx, time.Duration(timeoutSeconds)*time.Second)
	defer cancel()

	client, err := mongo.Connect(timeoutCtx, opts)
	if err != nil {
		return nil, err
	}

	if err := client.Ping(timeoutCtx, nil); err != nil {
		return nil, err
	}

	return client, nil
}

// Disconnect closes the MongoDB client connection using the provided timeout
// in seconds. If timeoutSeconds is zero or negative, a default of 10 seconds
// is used.
func Disconnect(ctx context.Context, client *mongo.Client, timeoutSeconds int) error {
	if timeoutSeconds <= 0 {
		timeoutSeconds = 10
	}
	timeoutCtx, cancel := context.WithTimeout(ctx, time.Duration(timeoutSeconds)*time.Second)
	defer cancel()
	return client.Disconnect(timeoutCtx)
}
