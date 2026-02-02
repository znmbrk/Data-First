package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/lib/pq"
)

type CreateUserRequest struct {
	Email string `json:"email"`
	Name  string `json:"name"`
}

type User struct {
	ID        int    `json:"id"`
	Email     string `json:"email"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
}

func getHealth(w http.ResponseWriter, r *http.Request) {
	fmt.Printf("Received request for /health\n")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]bool{
		"ok": true,
	})
}

func createUserHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req CreateUserRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		if req.Email == "" || req.Name == "" {
			http.Error(w, "email and name are required", http.StatusBadRequest)
			return
		}

		var user User
		err := db.QueryRow(
			`INSERT INTO users (email, name)
			VALUES ($1, $2)
			RETURNING id, email, name, created_at`,
			req.Email, req.Name,
		).Scan(&user.ID, &user.Email, &user.Name, &user.CreatedAt)

		if err != nil {
			if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23505" {
				http.Error(w, "email already exists", http.StatusConflict)
				return
			}
			log.Printf("failed to create user: %v", err)
			http.Error(w, "failed to create user", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(user)
	}

}

func listUserHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.Query(`SELECT id, email, name, created_at FROM users`)
		if err != nil {
			log.Printf("failed to list users: %v", err)
			http.Error(w, "failed to list users", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		users := []User{}
		for rows.Next() {
			var u User
			if err := rows.Scan(&u.ID, &u.Email, &u.Name, &u.CreatedAt); err != nil {
				log.Printf("failed to scan user: %v", err)
				http.Error(w, "failed to list users", http.StatusInternalServerError)
				return
			}
			users = append(users, u)
		}
		if err := rows.Err(); err != nil {
			log.Printf("row iteration error: %v", err)
			http.Error(w, "failed to list users", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(users)
	}
}

func usersHandler(db *sql.DB) http.HandlerFunc {
	create := createUserHandler(db)
	list := listUserHandler(db)

	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			create(w, r)
		case http.MethodGet:
			list(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}
}

func getUserbyIDHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		idStr := strings.TrimPrefix(r.URL.Path, "/users/")
		if idStr == "" {
			http.Error(w, "user ID is required", http.StatusBadRequest)
			return
		}

		id, err := strconv.Atoi(idStr)
		if err != nil || id <= 0 {
			http.Error(w, "invalid user ID", http.StatusBadRequest)
			return
		}

		var (
			u         User
			createdAt time.Time
		)
		err = db.QueryRow(
			`SELECT id, email, name, created_at
			FROM users
			WHERE id = $1`,
			id,
		).Scan(&u.ID, &u.Email, &u.Name, &createdAt)

		if err == sql.ErrNoRows {
			http.Error(w, "user not found", http.StatusNotFound)
			return
		}

		if err != nil {
			log.Printf("failed to get user: %v", err)
			http.Error(w, "failed to get user", http.StatusInternalServerError)
			return
		}
		u.CreatedAt = createdAt.UTC().Format(time.RFC3339)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(u)
	}
}

func main() {
	db, err := sql.Open(
		"postgres",
		"postgres://todo:todo@localhost:5432/todo?sslmode=disable",
	)
	if err != nil {
		log.Fatalf("failed to connect to the database: %v", err)
	}

	var one int
	err = db.QueryRow("SELECT 1").Scan(&one)
	if err != nil || one != 1 {
		log.Fatalf("database ping failed: %v", err)
	}
	fmt.Println("database connection established")

	http.HandleFunc("/health", getHealth)
	http.HandleFunc("/users", usersHandler(db))
	http.HandleFunc("/users/", getUserbyIDHandler(db))

	log.Println("listening on :3333")
	log.Fatal(http.ListenAndServe(":3333", nil))
}
