package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const serverAddress = ":4000"

// Course is the API's data model. Struct tags control the JSON field names.
type Course struct {
	CourseID    string  `json:"courseid"`
	CourseName  string  `json:"coursename"`
	CoursePrice int     `json:"price"`
	Author      *Author `json:"author,omitempty"`
}

// Author is a nested value in a Course. A pointer makes it optional.
type Author struct {
	FullName string `json:"fullname"`
	Website  string `json:"website"`
}

// IsEmpty is a method: a function with a receiver. It helps validate a Course.
func (course Course) IsEmpty() bool {
	return strings.TrimSpace(course.CourseName) == ""
}

// courseStore is an in-memory stand-in for a database. The mutex protects the
// slice and nextID when multiple HTTP requests access them at the same time.
type courseStore struct {
	mu      sync.RWMutex
	courses []Course
	nextID  int
}

func newCourseStore() *courseStore {
	return &courseStore{
		courses: []Course{
			{
				CourseID:    "2",
				CourseName:  "ReactJS",
				CoursePrice: 299,
				Author:      &Author{FullName: "Muzakkir Hossain Minhaz", Website: "www.minhazlabs.com"},
			},
			{
				CourseID:    "4",
				CourseName:  "MERN Stack",
				CoursePrice: 199,
				Author:      &Author{FullName: "Muzakkir Hossain Minhaz", Website: "www.minhazlabs.com"},
			},
		},
		nextID: 5,
	}
}

// list returns a copy so callers cannot change the store's slice.
func (store *courseStore) list() []Course {
	store.mu.RLock()
	defer store.mu.RUnlock()

	courses := make([]Course, len(store.courses))
	copy(courses, store.courses)
	return courses
}

func (store *courseStore) get(id string) (Course, bool) {
	store.mu.RLock()
	defer store.mu.RUnlock()

	for _, course := range store.courses {
		if course.CourseID == id {
			return course, true
		}
	}
	return Course{}, false
}

func (store *courseStore) create(course Course) Course {
	store.mu.Lock()
	defer store.mu.Unlock()

	course.CourseID = strconv.Itoa(store.nextID)
	store.nextID++
	store.courses = append(store.courses, course)
	return course
}

func (store *courseStore) update(id string, replacement Course) (Course, bool) {
	store.mu.Lock()
	defer store.mu.Unlock()

	for index, course := range store.courses {
		if course.CourseID == id {
			replacement.CourseID = id
			store.courses[index] = replacement
			return replacement, true
		}
	}
	return Course{}, false
}

func (store *courseStore) delete(id string) (Course, bool) {
	store.mu.Lock()
	defer store.mu.Unlock()

	for index, course := range store.courses {
		if course.CourseID == id {
			copy(store.courses[index:], store.courses[index+1:])
			store.courses[len(store.courses)-1] = Course{}
			store.courses = store.courses[:len(store.courses)-1]
			return course, true
		}
	}
	return Course{}, false
}

// courseAPI groups the dependencies handlers need. This avoids package-level
// mutable state and makes the handlers easier to test.
type courseAPI struct {
	store *courseStore
}

func main() {
	api := &courseAPI{store: newCourseStore()}
	router := http.NewServeMux()

	// A catch-all route works with ServeMux in both old and new Go build modes.
	router.HandleFunc("/", api.route)

	server := &http.Server{
		Addr:              serverAddress,
		Handler:           requestLogger(router),
		ReadHeaderTimeout: 5 * time.Second,
	}

	fmt.Printf("Course API listening at http://localhost%s\n", serverAddress)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

// route matches paths and HTTP methods, then delegates to the relevant handler.
func (api *courseAPI) route(w http.ResponseWriter, request *http.Request) {
	switch request.URL.Path {
	case "/":
		if request.Method != http.MethodGet {
			methodNotAllowed(w, http.MethodGet)
			return
		}
		api.serveHome(w, request)
	case "/courses":
		if request.Method != http.MethodGet {
			methodNotAllowed(w, http.MethodGet)
			return
		}
		api.getAllCourses(w, request)
	case "/course":
		if request.Method != http.MethodPost {
			methodNotAllowed(w, http.MethodPost)
			return
		}
		api.createOneCourse(w, request)
	default:
		const coursePrefix = "/course/"
		if !strings.HasPrefix(request.URL.Path, coursePrefix) {
			writeError(w, http.StatusNotFound, "route not found")
			return
		}

		id := strings.TrimPrefix(request.URL.Path, coursePrefix)
		if id == "" || strings.Contains(id, "/") {
			writeError(w, http.StatusNotFound, "route not found")
			return
		}

		switch request.Method {
		case http.MethodGet:
			api.getOneCourse(w, request, id)
		case http.MethodPut:
			api.updateOneCourse(w, request, id)
		case http.MethodDelete:
			api.deleteOneCourse(w, request, id)
		default:
			methodNotAllowed(w, http.MethodGet, http.MethodPut, http.MethodDelete)
		}
	}
}

func methodNotAllowed(w http.ResponseWriter, allowedMethods ...string) {
	w.Header().Set("Allow", strings.Join(allowedMethods, ", "))
	writeError(w, http.StatusMethodNotAllowed, "method not allowed")
}

func (api *courseAPI) serveHome(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintln(w, "<h1>Welcome to the Go courses API</h1>")
	fmt.Fprintln(w, "<p>Try GET /courses to see the available courses.</p>")
}

func (api *courseAPI) getAllCourses(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, api.store.list())
}

func (api *courseAPI) getOneCourse(w http.ResponseWriter, _ *http.Request, id string) {
	course, found := api.store.get(id)
	if !found {
		writeError(w, http.StatusNotFound, "course not found")
		return
	}

	writeJSON(w, http.StatusOK, course)
}

func (api *courseAPI) createOneCourse(w http.ResponseWriter, request *http.Request) {
	var course Course
	if err := decodeJSON(w, request, &course); err != nil {
		writeRequestError(w, err)
		return
	}
	if err := validateCourse(course); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	created := api.store.create(course)
	w.Header().Set("Location", "/course/"+created.CourseID)
	writeJSON(w, http.StatusCreated, created)
}

func (api *courseAPI) updateOneCourse(w http.ResponseWriter, request *http.Request, id string) {
	var course Course
	if err := decodeJSON(w, request, &course); err != nil {
		writeRequestError(w, err)
		return
	}
	if err := validateCourse(course); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	updated, found := api.store.update(id, course)
	if !found {
		writeError(w, http.StatusNotFound, "course not found")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (api *courseAPI) deleteOneCourse(w http.ResponseWriter, _ *http.Request, id string) {
	deleted, found := api.store.delete(id)
	if !found {
		writeError(w, http.StatusNotFound, "course not found")
		return
	}
	writeJSON(w, http.StatusOK, deleted)
}

func validateCourse(course Course) error {
	if course.IsEmpty() {
		return errors.New("coursename is required")
	}
	if course.CoursePrice < 0 {
		return errors.New("price cannot be negative")
	}
	return nil
}

// decodeJSON limits request size, rejects unknown fields, and requires one
// complete JSON value. The decoder returns errors instead of hiding bad input.
func decodeJSON(w http.ResponseWriter, request *http.Request, destination any) error {
	request.Body = http.MaxBytesReader(w, request.Body, 1<<20)

	decoder := json.NewDecoder(request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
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

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		// Once headers are written, a second HTTP error response is not possible.
		log.Printf("encode JSON response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, struct {
		Error string `json:"error"`
	}{Error: message})
}

// Middleware is a function that wraps an http.Handler to add shared behavior.
func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		started := time.Now()
		next.ServeHTTP(w, request)
		log.Printf("%s %s (%s)", request.Method, request.URL.Path, time.Since(started))
	})
}

/*
	REST API examples:

	GET    /courses       List all courses
	GET    /course/2      Get a course by ID
	POST   /course        Create a course
	PUT    /course/2      Replace a course
	DELETE /course/2      Delete a course

	Create a course with:
	curl.exe -X POST http://localhost:4000/course `
	  -H "Content-Type: application/json" `
	  -d '{"coursename":"Go REST API","price":99,"author":{"fullname":"Ada Lovelace","website":"example.com"}}'

	This example demonstrates structs and JSON tags, pointers, methods, slices,
	functions, errors, loops, validation, HTTP handlers, routing, middleware,
	concurrency-safe shared state, and JSON request/response encoding.
*/
