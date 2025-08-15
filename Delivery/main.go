package main

import (
	"context"
	"log"
	"os"
	"urlshortener/Delivery/handler"
	"urlshortener/Delivery/router"
	"urlshortener/Infrastructure/mongodb"
	usecase "urlshortener/Usecase"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	// 1. Load Environment variables from .env file
	if err := godotenv.Load(); err != nil { //godotenv.Load() - responsible for reading the .env file
		log.Println("Warning: .env file not found, using system environment variables.")
	}

	// 2. Get configuration from environment using os.Getenv()- to read the values in Parameter
	mongoURI := os.Getenv("MONGODB_URI")
	dbName := os.Getenv("MONGODB_DATABASE")
	appPort := os.Getenv("APP_PORT")

	if mongoURI == "" {
		log.Fatal("MONGODB_URI environment variable is required")
	}

	if dbName == "" {
		dbName = "url_shortner_db"
	}

	if appPort == "" {
		appPort = "8080"
	}
	// connect to mongodb
	clientOptions := options.Client().ApplyURI(mongoURI)
	client, err := mongo.Connect(context.TODO(), clientOptions)
	if err != nil {
		log.Fatal("Failed to connect to MongoD:", err)
	}

	err = client.Ping(context.TODO(), nil)
	if err != nil {
		log.Fatal("MongoDB ping failed:", err)
	}
	log.Println("Connected to MongoDB!")

	database := client.Database(dbName)
	// repo instance
	urlRepository := mongodb.NewURLRepository(database)
	// usecase unstance
	urlUsecase := usecase.NewURLUsecase(urlRepository)
	// handler instance
	urlHandler := handler.NewURLHandler(urlUsecase)
	// setup the router
	router := router.SetupRouter(urlHandler)
	// start the server
	log.Printf("Server starting on port %s...", appPort)
	if err := router.Run(":" + appPort); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
