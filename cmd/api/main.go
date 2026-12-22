package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/mail"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type Problem struct {
	ID         int    `json:"id"`
	Title      string `json:"title"`
	Difficulty string `json:"difficulty"`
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

func listProblems(ctx context.Context, pool *pgxpool.Pool) ([]Problem, error) {

	rows, err := pool.Query(ctx, "SELECT id, title, difficulty FROM problems ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	problems := []Problem{}
	for rows.Next() {
		var problem Problem
		if err := rows.Scan(&problem.ID, &problem.Title, &problem.Difficulty); err != nil {
			return nil, err
		}
		problems = append(problems, problem)
	}

	return problems, rows.Err()
}

func findProblemByID(ctx context.Context, pool *pgxpool.Pool, id int) (Problem, error) {

	var problem Problem

	err := pool.QueryRow(ctx, "SELECT id, title , difficulty FROM problems WHERE id = $1", id).Scan(&problem.ID, &problem.Title, &problem.Difficulty)

	return problem, err
}

func findUserByUsername(ctx context.Context, pool *pgxpool.Pool, username string) (int, string, error) {
	var id int
	var passwordHash string

	err := pool.QueryRow(ctx, "SELECT id, password_hash FROM users WHERE username = $1", username).Scan(&id, &passwordHash)

	return id, passwordHash, err
}

type registerRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func validateEmail(email string) bool {
	addr, err := mail.ParseAddress(email)
	return err == nil && addr.Address == email
}

func createUser(ctx context.Context, pool *pgxpool.Pool, username, email, passwordHash string) (int, error) {

	const query = `
	INSERT INTO users (username, email, password_hash)
	VALUES ($1, $2, $3)
	RETURNING id
	`

	var id int
	err := pool.QueryRow(ctx, query, username, email, passwordHash).Scan(&id)

	return id, err
}

func newRouter(
	lookupProblem func(context.Context, int) (Problem, error),
	insertUser func(context.Context, string, string, string) (int, error),
	lookupUser func(context.Context, string) (int, string, error),
	problemsList func(context.Context) ([]Problem, error),
) http.Handler {

	router := chi.NewRouter()
	router.Use(logRequest)

	router.Post("/api/v1/auth/register", func(w http.ResponseWriter, r *http.Request) {

		var request registerRequest

		decoder := json.NewDecoder(r.Body)

		if err := decoder.Decode(&request); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid JSON body")
			return
		}

		var extra any
		if err := decoder.Decode(&extra); err != io.EOF {
			writeJSONError(w, http.StatusBadRequest, "body must contain exactly one JSON object")
			return
		}

		if strings.TrimSpace(request.Username) == "" {
			writeJSONError(w, http.StatusBadRequest, "username is required")
			return
		}

		if !validateEmail(request.Email) {
			writeJSONError(w, http.StatusBadRequest, "give a valid Email")
			return
		}

		if request.Password == "" {
			writeJSONError(w, http.StatusBadRequest, "password is required")
			return
		}

		if len(request.Password) > 72 {
			writeJSONError(w, http.StatusBadRequest, "password must be at most 72 bytes")
			return
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)

		if err != nil {
			log.Printf("could not hash registration password: %v", err)
			writeJSONError(w, http.StatusInternalServerError, "could not register user")
			return
		}

		id, err := insertUser(r.Context(), request.Username, request.Email, string(hash))

		if err != nil {
			log.Printf("could not insert user: %v", err)
			writeJSONError(w, http.StatusInternalServerError, "could not register user")
			return
		}

		w.Header().Set("Content-Type", "application/json")

		w.WriteHeader(http.StatusCreated)

		if err := json.NewEncoder(w).Encode(map[string]int{"id": id}); err != nil {
			log.Printf("could not send registration response: %v", err)
		}
	})

	router.Post("/api/v1/auth/login", func(w http.ResponseWriter, r *http.Request) {

		var request registerRequest

		decoder := json.NewDecoder(r.Body)

		if err := decoder.Decode(&request); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid JSON body")
			return
		}

		var extra any
		if err := decoder.Decode(&extra); err != io.EOF {
			writeJSONError(w, http.StatusBadRequest, "body must contain exactly one JSON object")
			return
		}

		_, password_hash, err := lookupUser(r.Context(), request.Username)

		if errors.Is(err, pgx.ErrNoRows) {
			writeJSONError(w, http.StatusUnauthorized, "invalid username or password")
			return
		}

		if err != nil {
			log.Printf("could not look up user: %v", err)
			writeJSONError(w, http.StatusInternalServerError, "could not log in")
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(password_hash), []byte(request.Password)); err != nil {
			writeJSONError(w, http.StatusUnauthorized, "invalid username or password")
			return
		}

		w.WriteHeader(http.StatusNoContent)
	})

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

		limit := 0
		if limitString := r.URL.Query().Get("limit"); limitString != "" {
			parsedLimit, err := strconv.Atoi(limitString)
			if err != nil || parsedLimit < 1 {
				writeJSONError(w, http.StatusBadRequest, "invalid limit")
				return
			}
			limit = parsedLimit
		}

		results, err := problemsList(r.Context())
		if err != nil {
			log.Printf("could not list problems: %v", err)
			writeJSONError(w, http.StatusInternalServerError, "could not load problems")
			return
		}

		if limit > 0 {
			results = results[:min(limit, len(results))]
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

	lookupUser := func(ctx context.Context, username string) (int, string, error) {
		return findUserByUsername(ctx, pool, username)
	}

	insertUser := func(ctx context.Context, username, email, passwordHash string) (int, error) {
		return createUser(ctx, pool, username, email, passwordHash)
	}

	problemsList := func(ctx context.Context) ([]Problem, error) {
		return listProblems(ctx, pool)
	}

	if err := http.ListenAndServe("127.0.0.1:8080", newRouter(lookupProblem, insertUser, lookupUser, problemsList)); err != nil {
		log.Fatal(err)
	}
}
