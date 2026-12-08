package router

import (
	"net/http"

	"github.com/gorilla/mux"
	"learning-golang/mongodb-api/controller"
)

// Router builds the HTTP routes and returns them as an http.Handler.
func Router(movies *controller.MovieController) *mux.Router {
	router := mux.NewRouter()

	router.HandleFunc("/api/movies", movies.GetAllMovies).Methods(http.MethodGet)
	router.HandleFunc("/api/movie", movies.CreateMovie).Methods(http.MethodPost)
	router.HandleFunc("/api/movie/{id}", movies.GetMovie).Methods(http.MethodGet)
	router.HandleFunc("/api/movie/{id}", movies.MarkAsWatched).Methods(http.MethodPut)
	router.HandleFunc("/api/movie/{id}", movies.DeleteMovie).Methods(http.MethodDelete)
	router.HandleFunc("/api/deleteallmovie", movies.DeleteAllMovies).Methods(http.MethodDelete)

	return router
}
