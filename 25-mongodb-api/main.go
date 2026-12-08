package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
	"learning-golang/mongodb-api/controller"
	"learning-golang/mongodb-api/router"
)

const (
	mongoURI       = "mongodb://localhost:27017"
	databaseName   = "netflix"
	collectionName = "watchlist"
	serverAddress  = ":4000"
)

/*
Start MongoDB locally, then run `go run .` from this module directory.

Routes:
  GET    /api/movies             List movies
  GET    /api/movie/{id}         Get one movie
  POST   /api/movie              Create a movie
  PUT    /api/movie/{id}         Mark a movie as watched
  DELETE /api/movie/{id}         Delete one movie
  DELETE /api/deleteallmovie     Delete every movie in the watchlist

Example (PowerShell):
  curl.exe -X POST http://localhost:4000/api/movie `
    -H "Content-Type: application/json" `
    -d '{"movie":"The Matrix","watched":false}'

This lesson demonstrates packages and imports, structs and tags, pointer
receivers, functions and errors, HTTP handlers, JSON, MongoDB, contexts,
defer, goroutines, channels, and graceful server shutdown.
*/

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	// Use a startup deadline so a missing local MongoDB server fails clearly.
	connectContext, cancelConnect := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelConnect()

	client, err := mongo.Connect(connectContext, options.Client().ApplyURI(mongoURI))
	if err != nil {
		return fmt.Errorf("connect to MongoDB: %w", err)
	}
	defer disconnectMongo(client)

	if err := client.Ping(connectContext, readpref.Primary()); err != nil {
		return fmt.Errorf("ping MongoDB at %s: %w", mongoURI, err)
	}
	cancelConnect()
	log.Printf("Connected to MongoDB at %s", mongoURI)

	movies := controller.NewMovieController(
		client.Database(databaseName).Collection(collectionName),
	)
	server := &http.Server{
		Addr:              serverAddress,
		Handler:           router.Router(movies),
		ReadHeaderTimeout: 5 * time.Second,
	}

	// A signal context lets Ctrl+C trigger a graceful HTTP shutdown.
	shutdownSignal, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	serverErrors := make(chan error, 1)
	go func() {
		log.Printf("Movie API listening at http://localhost%s", serverAddress)
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("start HTTP server: %w", err)
	case <-shutdownSignal.Done():
		log.Println("Shutting down movie API...")
	}

	shutdownContext, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()
	if err := server.Shutdown(shutdownContext); err != nil {
		return fmt.Errorf("shut down HTTP server: %w", err)
	}

	if err := <-serverErrors; err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("HTTP server stopped unexpectedly: %w", err)
	}
	return nil
}

func disconnectMongo(client *mongo.Client) {
	// Disconnect with a fresh context because the startup context has expired
	// by the time the server is shutting down.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := client.Disconnect(ctx); err != nil {
		log.Printf("disconnect from MongoDB: %v", err)
	}
}
