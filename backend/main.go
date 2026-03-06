package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

var db *sql.DB

type ScoreUpdate struct {
	PlayerID  int   `json:"player_id"`
	Delta     int   `json:"delta"`
	Timestamp int64 `json:"timestamp"`
}

type Player struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Score     int    `json:"score"`
	CreatedAt string `json:"created_at"`
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using environment variables")
	}

	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")

	if dbHost == "" || dbPort == "" || dbUser == "" || dbName == "" {
		log.Fatal("Database configuration missing. Set DB_HOST, DB_PORT, DB_USER, DB_NAME environment variables")
	}

	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPassword, dbName)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}

	if err = db.Ping(); err != nil {
		log.Fatal(err)
	}

	r := mux.NewRouter()

	r.HandleFunc("/api/players", getPlayers).Methods("GET")
	r.HandleFunc("/api/players", createPlayer).Methods("POST")
	r.HandleFunc("/api/players/{id}", updatePlayer).Methods("PATCH")
	r.HandleFunc("/api/players/{id}", deletePlayer).Methods("DELETE")
	r.HandleFunc("/api/scores", getScores).Methods("GET")
	r.HandleFunc("/api/scores", recordScore).Methods("POST")

	fmt.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}

func getPlayers(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, name, score, created_at FROM players ORDER BY id")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var players []Player
	for rows.Next() {
		var p Player
		var createdAt time.Time
		err := rows.Scan(&p.ID, &p.Name, &p.Score, &createdAt)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		p.CreatedAt = createdAt.Format(time.RFC3339)
		players = append(players, p)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(players)
}

func createPlayer(w http.ResponseWriter, r *http.Request) {
	var player Player
	if err := json.NewDecoder(r.Body).Decode(&player); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	err := db.QueryRow(
		"INSERT INTO players (name, score) VALUES ($1, $2) RETURNING id, created_at",
		player.Name, player.Score,
	).Scan(&player.ID, &player.CreatedAt)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(player)
}

func updatePlayer(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var update ScoreUpdate
	if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var currentScore int
	err := db.QueryRow("SELECT score FROM players WHERE id = $1", id).Scan(&currentScore)
	if err == sql.ErrNoRows {
		http.Error(w, "Player not found", http.StatusNotFound)
		return
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	newScore := currentScore + update.Delta

	_, err = db.Exec("UPDATE players SET score = $1 WHERE id = $2", newScore, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	_, err = db.Exec(
		"INSERT INTO scores (player_id, delta, timestamp) VALUES ($1, $2, $3)",
		id, update.Delta, time.Now().Unix(),
	)
	if err != nil {
		log.Printf("Warning: failed to record score: %v", err)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":    id,
		"score": newScore,
		"delta": update.Delta,
	})
}

func deletePlayer(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	_, err := db.Exec("DELETE FROM players WHERE id = $1", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func getScores(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(`
		SELECT s.id, s.player_id, p.name, s.delta, s.timestamp 
		FROM scores s 
		JOIN players p ON s.player_id = p.id 
		ORDER BY s.timestamp DESC 
		LIMIT 100
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type ScoreRecord struct {
		ID         int    `json:"id"`
		PlayerID   int    `json:"player_id"`
		PlayerName string `json:"player_name"`
		Delta      int    `json:"delta"`
		Timestamp  string `json:"timestamp"`
	}

	var scores []ScoreRecord
	for rows.Next() {
		var s ScoreRecord
		var timestamp time.Time
		err := rows.Scan(&s.ID, &s.PlayerID, &s.PlayerName, &s.Delta, &timestamp)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		s.Timestamp = timestamp.Format(time.RFC3339)
		scores = append(scores, s)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(scores)
}

func recordScore(w http.ResponseWriter, r *http.Request) {
	var update ScoreUpdate
	if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	_, err := db.Exec(
		"INSERT INTO scores (player_id, delta, timestamp) VALUES ($1, $2, to_timestamp($3))",
		update.PlayerID, update.Delta, float64(update.Timestamp),
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(update)
}
