package database

import (
	"context"
	"log"
	"time"

	"github.com/joey17520/x-clone-rn/config"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func DBConnection(env *config.Env) *mongo.Database {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(env.MONGO_URI))
	if err != nil {
		log.Fatalf("Unable to connect to mongodb: %e", err)
	}

	// Check the connection
	err = client.Ping(ctx, nil)
	if err != nil {
		log.Fatalf("Failed to ping MongoDB: %e", err)
	}

	db := client.Database(env.MONGO_DATABASE)

	return db
}
