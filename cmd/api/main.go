package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Problem struct {
	ID         int    `json:"id"`
	Title      string `json:"title"`
	Difficulty string `json:"difficulty"`
}

var problems = []Problem{
	{ID: 1, Title: "Sum Two Numbers"},
	{ID: 2, Title: "Find the Maximum"},
	{ID: 3, Title: "Count Vowels"},
	{ID: 4, Title: "Reverse a String"},
	{ID: 5, Title: "Prime Check"},
	{ID: 6, Title: "Binary Search"},
	{ID: 7, Title: "Sort an Array"},
	{ID: 8, Title: "Fibonacci Number"},
	{ID: 9, Title: "Two Sum"},
	{ID: 10, Title: "Longest Subsequence"},
}

type validateProblemRequest struct {
	Title string `json:"title"`
}

func writeJSONError(w http.ResponseWriter, status int, message string) {

	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(map[string]string{"error": message}); err != nil {
		log.Printf("could not write JSON error %v", err)
	}

}

func logRequest(next http.Handler) http.Handler {

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})

}

func findProblemByID(ctx context.Context, pool *pgxpool.Pool, id int) (Problem, error) {

	var problem Problem

	err := pool.QueryRow(ctx, "SELECT id, title , difficulty FROM problems WHERE id = $1", id).Scan(&problem.ID, &problem.Title, &problem.Difficulty)

	return problem, err
}

func newRouter(lookupProblem func(context.Context, int) (Problem, error)) http.Handler {

	router := chi.NewRouter()
	router.Use(logRequest)

	router.Get("/health", func(w http.ResponseWriter, r *http.Request) {

		w.Write([]byte("ok"))
	})

	router.Post("/api/v1/problems/validate", func(w http.ResponseWriter, r *http.Request) {

		var input validateProblemRequest

		// if err := json.NewDecoder(r.Body).Decode(&input); err!=nil {
		// 	http.Error(w, "invalid JSON Body" , http.StatusBadRequest)
		// 	return
		// }

		decoder := json.NewDecoder(r.Body)

		if err := decoder.Decode(&input); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid JSON body")
			return
		}

		var extra any

		if err := decoder.Decode(&extra); err != io.EOF {
			writeJSONError(w, http.StatusBadRequest, "body must contain exactly one JSON object")
			return
		}

		if strings.TrimSpace(input.Title) == "" {
			// http.Error(w, "Title is Required" , http.StatusBadRequest)
			writeJSONError(w, http.StatusBadRequest, "Title is Required")
			return
		}

		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(input); err != nil {
			log.Printf("could not send validation response: %v", err)
		}

	})

	router.Get("/api/v1/problems", func(w http.ResponseWriter, r *http.Request) {

		results := problems

		limitString := r.URL.Query().Get("limit")

		if limitString != "" {

			limit, err := strconv.Atoi(limitString)

			if err != nil || limit < 1 {
				writeJSONError(w, http.StatusBadRequest, "invalid limit")
				return
			}

			limit = min(limit, len(problems))
			results = problems[:limit]
		}

		w.Header().Set("Content-Type", "application/json")

		encoder := json.NewEncoder(w)

		if err := encoder.Encode(results); err != nil {
			log.Printf("encode problems :%v", err)
		}

	})

	router.Get("/api/v1/problems/{id}", func(w http.ResponseWriter, r *http.Request) {

		idString := chi.URLParam(r, "id")

		id, err := strconv.Atoi(idString)

		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid id")
			return
		}

		problem, err := lookupProblem(r.Context(), id)

		if errors.Is(err, pgx.ErrNoRows) {
			writeJSONError(w, http.StatusNotFound, "problem not found")
			return
		}

		if err != nil {
			log.Printf("could not look up problem %d: %v", id, err)
			writeJSONError(w, http.StatusInternalServerError, "could not load problem")
			return
		}

		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(problem); err != nil {
			log.Printf("Couldn't write problem %d : %v", id, err)
		}

	})

	return router
}

func main() {

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, "")
	if err != nil {
		log.Println("Could not set up Db pool :", err)
		return
	}

	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Printf("Coudln't connect to PostgreSQL:%v", err)
		return
	}

	log.Println("Connected to PostgreSQL")

	lookupProblem := func(ctx context.Context, id int) (Problem, error) {
		return findProblemByID(ctx, pool, id)
	}

	if err := http.ListenAndServe("127.0.0.1:8080", newRouter(lookupProblem)); err != nil {
		log.Fatal(err)
	}
}
