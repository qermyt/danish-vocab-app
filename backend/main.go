package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"

	_ "github.com/lib/pq"
)

type Word struct {
	ID      int    `json:"id"`
	Danish  string `json:"danish"`
	English string `json:"english"`
}

type CheckRequest struct {
	WordID int    `json:"word_id"`
	Answer string `json:"answer"`
}

type CheckResponse struct {
	Correct       bool   `json:"correct"`
	CorrectAnswer string `json:"correct_answer,omitempty"`
}

var db *sql.DB

func main() {
	connStr := getEnv("DATABASE_URL", "postgres://vocab_user:vocab_pass@localhost:5433/vocabulary?sslmode=disable")

	var err error
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	if err = db.Ping(); err != nil {
		log.Fatal("Failed to ping database:", err)
	}
	log.Println("Connected to database")

	mux := http.NewServeMux()
	mux.HandleFunc("/api/word", corsMiddleware(handleGetWord))
	mux.HandleFunc("/api/check", corsMiddleware(handleCheckAnswer))

	port := getEnv("PORT", "8080")
	log.Printf("Server starting on port %s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal("Server failed:", err)
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func corsMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next(w, r)
	}
}

func handleGetWord(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var word Word
	err := db.QueryRow("SELECT id, danish, english FROM words ORDER BY RANDOM() LIMIT 1").Scan(&word.ID, &word.Danish, &word.English)
	if err != nil {
		log.Printf("Error fetching word: %v", err)
		http.Error(w, "Failed to fetch word", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(struct {
		ID     int    `json:"id"`
		Danish string `json:"danish"`
	}{
		ID:     word.ID,
		Danish: word.Danish,
	})
}

func handleCheckAnswer(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CheckRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	var correctAnswer string
	err := db.QueryRow("SELECT english FROM words WHERE id = $1", req.WordID).Scan(&correctAnswer)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Word not found", http.StatusNotFound)
			return
		}
		log.Printf("Error checking answer: %v", err)
		http.Error(w, "Failed to check answer", http.StatusInternalServerError)
		return
	}

	isCorrect := strings.EqualFold(strings.TrimSpace(req.Answer), strings.TrimSpace(correctAnswer))

	response := CheckResponse{
		Correct: isCorrect,
	}
	if !isCorrect {
		response.CorrectAnswer = correctAnswer
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
