package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type Problem struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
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

func main() {

	router := chi.NewRouter()

	router.Get("/health", func(w http.ResponseWriter, r *http.Request) {

		w.Write([]byte("ok"))
	})

	router.Get("/api/v1/problems", func(w http.ResponseWriter, r *http.Request) {

		results := problems

		limitString := r.URL.Query().Get("limit")

		if limitString != "" {

			limit, err := strconv.Atoi(limitString)

			if err != nil || limit < 1 {
				http.Error(w, "Invalid Limit", http.StatusBadRequest)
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
			http.Error(w, "invalid problem id", http.StatusBadRequest)
			return
		}

		for _, problem := range problems {

			if problem.ID == id {
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(problem) //here error handling is not needed as we are using things we can fs encode
				return
			}
		}

		http.NotFound(w, r)
	})

	if err := http.ListenAndServe("127.0.0.1:8080", router); err != nil {
		log.Fatal(err)
	}

}
