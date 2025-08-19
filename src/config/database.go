package config

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var MongoClient *mongo.Client

func ConnectDB() {
	uri := os.Getenv("MONGO_URI")
	dbName := os.Getenv("MONGO_DB")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		log.Fatal("Failed To Connect Database :", err)

		fmt.Println("Failed To Connect Database : ", err)
	}

	if err := client.Ping(ctx, nil); err != nil {
		log.Fatal("Failed to ping MongoDB:", err)
		fmt.Println("Failed To Ping Database : ", err)
	}

	fmt.Println("Success To Connect Database:", dbName)
	MongoClient = client
}

func GetDB() *mongo.Database {
	return MongoClient.Database(os.Getenv("MONGO_DB"))
}
