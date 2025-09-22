package main

import (
	"context"
	"inventory-service/config"
	application "inventory-service/internal/application/services"
	http_adapter "inventory-service/internal/infrastructure/http"
	mongodb_adapter "inventory-service/internal/infrastructure/mongodb"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {

	config := config.LoadConfig()

	client, err := mongo.Connect(context.TODO(), options.Client().ApplyURI(config.MONGODBCONN))
	if err != nil {
		log.Fatal("Failed to connect to MongoDB:", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err = client.Ping(ctx, nil)
	if err != nil {
		log.Fatal("Failed to ping MongoDB:", err)
	}
	log.Println("Connected to MongoDB")

	itemRepo := mongodb_adapter.NewMongoRepo(*client)
	service := application.NewInventoryService(itemRepo)
	handler := http_adapter.NewHandler(service)
	router := mux.NewRouter()
	http_adapter.SetupRoutes(router, handler)
	http.ListenAndServe(":"+config.PORT, router)
}
