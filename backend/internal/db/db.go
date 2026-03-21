package db

import (
	"context"
	"log"
	"time"

	"github.com/amirrajj-dev/go-notes-crud/internal/configs"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

type MongoInstance struct {
	Client   *mongo.Client
	Database *mongo.Database
}

var MI MongoInstance

func ConnectToDb() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(configs.Configs.MONGO_URL))
	if err != nil {
		log.Fatalf("failed to connect to the db 📝")
		return
	}
	pingCtx, pingCancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer pingCancel()
	if err := client.Ping(pingCtx, readpref.Primary()); err != nil {
		log.Fatalf("failed to ping database 📝")
		return
	}
	log.Println("connected to the db successfully 📝")
	MI = MongoInstance{
		Client:   client,
		Database: client.Database(configs.Configs.MONGO_DB_NAME),
	}
}

func DisconnectFromDb() {
	if MI.Client != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := MI.Client.Disconnect(ctx);err != nil {
			log.Printf("failed to disconnect from database 📝 : %v" , err)
		}
		log.Println("disconnected from db successfully 📝")
	}
}
