package controller

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"learning-golang/mongodb-api/model"
)

const (
	requestBodyLimit = 1 << 20
	databaseTimeout  = 10 * time.Second
)

// MovieController holds the MongoDB collection used by its HTTP handlers.
// Injecting the collection avoids hidden package-level database connections.
type MovieController struct {
	collection *mongo.Collection
}

func NewMovieController(collection *mongo.Collection) *MovieController {
	return &MovieController{collection: collection}
}

func (controller *MovieController) GetAllMovies(w http.ResponseWriter, request *http.Request) {
	ctx, cancel := context.WithTimeout(request.Context(), databaseTimeout)
	defer cancel()

	cursor, err := controller.collection.Find(ctx, bson.D{})
	if err != nil {
		writeDatabaseError(w, "find movies", err)
		return
	}
	defer cursor.Close(ctx)

	// Initialize an empty slice so an empty collection is encoded as [] rather
	// than null in JSON.
	movies := make([]model.Movie, 0)
	if err := cursor.All(ctx, &movies); err != nil {
		writeDatabaseError(w, "read movies", err)
		return
	}
	writeJSON(w, http.StatusOK, movies)
}

func (controller *MovieController) GetMovie(w http.ResponseWriter, request *http.Request) {
	id, err := parseMovieID(mux.Vars(request)["id"])
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(request.Context(), databaseTimeout)
	defer cancel()

	var movie model.Movie
	err = controller.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&movie)
	if errors.Is(err, mongo.ErrNoDocuments) {
		writeError(w, http.StatusNotFound, "movie not found")
		return
	}
	if err != nil {
		writeDatabaseError(w, "find movie", err)
		return
	}
	writeJSON(w, http.StatusOK, movie)
}

func (controller *MovieController) CreateMovie(w http.ResponseWriter, request *http.Request) {
	var movie model.Movie
	if err := decodeMovie(w, request, &movie); err != nil {
		writeRequestError(w, err)
		return
	}
	if strings.TrimSpace(movie.Movie) == "" {
		writeError(w, http.StatusBadRequest, "movie is required")
		return
	}

	ctx, cancel := context.WithTimeout(request.Context(), databaseTimeout)
	defer cancel()

	result, err := controller.collection.InsertOne(ctx, movie)
	if err != nil {
		writeDatabaseError(w, "create movie", err)
		return
	}

	id, ok := result.InsertedID.(primitive.ObjectID)
	if !ok {
		log.Printf("create movie returned unexpected ID type %T", result.InsertedID)
		writeError(w, http.StatusInternalServerError, "could not create movie")
		return
	}
	movie.ID = id
	w.Header().Set("Location", "/api/movie/"+id.Hex())
	writeJSON(w, http.StatusCreated, movie)
}

// MarkAsWatched uses FindOneAndUpdate to return the document after the update.
func (controller *MovieController) MarkAsWatched(w http.ResponseWriter, request *http.Request) {
	id, err := parseMovieID(mux.Vars(request)["id"])
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(request.Context(), databaseTimeout)
	defer cancel()

	filter := bson.M{"_id": id}
	update := bson.M{"$set": bson.M{"watched": true}}
	findOptions := options.FindOneAndUpdate().SetReturnDocument(options.After)

	var movie model.Movie
	err = controller.collection.FindOneAndUpdate(ctx, filter, update, findOptions).Decode(&movie)
	if errors.Is(err, mongo.ErrNoDocuments) {
		writeError(w, http.StatusNotFound, "movie not found")
		return
	}
	if err != nil {
		writeDatabaseError(w, "mark movie as watched", err)
		return
	}
	writeJSON(w, http.StatusOK, movie)
}

func (controller *MovieController) DeleteMovie(w http.ResponseWriter, request *http.Request) {
	id, err := parseMovieID(mux.Vars(request)["id"])
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(request.Context(), databaseTimeout)
	defer cancel()

	result, err := controller.collection.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		writeDatabaseError(w, "delete movie", err)
		return
	}
	if result.DeletedCount == 0 {
		writeError(w, http.StatusNotFound, "movie not found")
		return
	}

	writeJSON(w, http.StatusOK, struct {
		DeletedID string `json:"deletedId"`
	}{DeletedID: id.Hex()})
}

func (controller *MovieController) DeleteAllMovies(w http.ResponseWriter, request *http.Request) {
	ctx, cancel := context.WithTimeout(request.Context(), databaseTimeout)
	defer cancel()

	result, err := controller.collection.DeleteMany(ctx, bson.D{})
	if err != nil {
		writeDatabaseError(w, "delete all movies", err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		DeletedCount int64 `json:"deletedCount"`
	}{DeletedCount: result.DeletedCount})
}

func parseMovieID(value string) (primitive.ObjectID, error) {
	id, err := primitive.ObjectIDFromHex(value)
	if err != nil {
		return primitive.NilObjectID, errors.New("movie id must be a 24-character hexadecimal ObjectID")
	}
	return id, nil
}

// decodeMovie rejects oversized, malformed, unknown, or multiple JSON values.
func decodeMovie(w http.ResponseWriter, request *http.Request, movie *model.Movie) error {
	request.Body = http.MaxBytesReader(w, request.Body, requestBodyLimit)
	decoder := json.NewDecoder(request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(movie); err != nil {
		var maxBytesError *http.MaxBytesError
		if errors.As(err, &maxBytesError) {
			return fmt.Errorf("request body is too large (maximum 1 MB): %w", err)
		}
		return fmt.Errorf("invalid JSON request body: %w", err)
	}

	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return errors.New("request body must contain only one JSON value")
		}
		return fmt.Errorf("invalid JSON request body: %w", err)
	}
	return nil
}

func writeRequestError(w http.ResponseWriter, err error) {
	var maxBytesError *http.MaxBytesError
	if errors.As(err, &maxBytesError) {
		writeError(w, http.StatusRequestEntityTooLarge, "request body is too large (maximum 1 MB)")
		return
	}
	writeError(w, http.StatusBadRequest, err.Error())
}

func writeDatabaseError(w http.ResponseWriter, operation string, err error) {
	log.Printf("%s: %v", operation, err)
	writeError(w, http.StatusInternalServerError, "database operation failed")
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		// Headers have already been sent, so report encoding failures in the log.
		log.Printf("encode JSON response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, struct {
		Error string `json:"error"`
	}{Error: message})
}
