package config

import (
	"context"
	"log"
	"os"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func ConnectDB() *mongo.Database {
    // step 1 — load .env
	

    // step 2 — read MONGO_URL and DB_NAME from env
	mongoURL:= os.Getenv("MONGO_URL")
	dbName:= os.Getenv("DB_NAME")

    // step 3 — connect to mongodb
	clientOptions:= options.Client().ApplyURI(mongoURL)
	client, err := mongo.Connect(clientOptions)
	if err !=nil{
		log.Fatal("Error connecting to MongoDB:", err)
	}
	// step 4 — ping to verify connection
	err = client.Ping(context.Background(), nil)
	if err != nil {
		log.Fatal("MongoDB ping failed:", err)
	}
	log.Println("MongoDB connected successfully!")


    // step 5 — return client.Database(dbName)
	return client.Database(dbName)
	
}