package main

import (
	"log"
	"net/http"
	"os"

	"hash-generation/db"
	"hash-generation/handlers"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, reading from system environment")
	}

	mongoURI := os.Getenv("MONGO_URI")

	if mongoURI == "" {
		log.Fatal("MONGO_URI is not set")
	}

	port := os.Getenv("PORT")
	
	if port == "" {
		port = "8080"
	}

	db.Connect(mongoURI)

	r := mux.NewRouter()

	r.HandleFunc("/health", handlers.HealthHandler).Methods(http.MethodGet)
	r.HandleFunc("/generate", handlers.GenerateHandler).Methods(http.MethodPost)
	r.HandleFunc("/hash/{hash}", handlers.GetHashHandler).Methods(http.MethodGet)

	log.Printf("server listening on :%s", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
