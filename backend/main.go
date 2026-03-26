package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"ti-scoreboard-backend/models"
)

var db *sql.DB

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

	r.HandleFunc("/api/users", getUsers).Methods("GET")
	r.HandleFunc("/api/users", createUser).Methods("POST")
	r.HandleFunc("/api/users/{id}", getUser).Methods("GET")

	r.HandleFunc("/api/games", getGames).Methods("GET")
	r.HandleFunc("/api/games", createGame).Methods("POST")
	r.HandleFunc("/api/games/{id}", getGame).Methods("GET")
	r.HandleFunc("/api/games/{id}/players", getGamePlayers).Methods("GET")
	r.HandleFunc("/api/games/{id}/players", addPlayer).Methods("POST")
	r.HandleFunc("/api/games/{id}/players/{playerId}", removePlayer).Methods("DELETE")

	r.HandleFunc("/api/factions", getFactions).Methods("GET")
	r.HandleFunc("/api/factions", createFaction).Methods("POST")

	r.HandleFunc("/api/objectives", getObjectives).Methods("GET")
	r.HandleFunc("/api/objectives", createObjective).Methods("POST")
	r.HandleFunc("/api/objectives/{id}/reveal", revealObjective).Methods("POST")

	r.HandleFunc("/api/scores", getScores).Methods("GET")
	r.HandleFunc("/api/scores", recordScore).Methods("POST")

	fmt.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}

func getUsers(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, username FROM users ORDER BY id")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Username); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		users = append(users, u)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

func createUser(w http.ResponseWriter, r *http.Request) {
	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	err := db.QueryRow(
		"INSERT INTO users (id, username, password) VALUES ($1, $2, $3) RETURNING id",
		user.ID, user.Username, user.Password,
	).Scan(&user.ID)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}

func getUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var user models.User
	err := db.QueryRow("SELECT id, username FROM users WHERE id = $1", id).Scan(&user.ID, &user.Username)
	if err == sql.ErrNoRows {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func getGames(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, name, active FROM games ORDER BY id")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var games []models.Game
	for rows.Next() {
		var g models.Game
		if err := rows.Scan(&g.ID, &g.Name, &g.Active); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		games = append(games, g)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(games)
}

func createGame(w http.ResponseWriter, r *http.Request) {
	var game models.Game
	if err := json.NewDecoder(r.Body).Decode(&game); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	err := db.QueryRow(
		"INSERT INTO games (id, name, active) VALUES ($1, $2, $3) RETURNING id",
		game.ID, game.Name, game.Active,
	).Scan(&game.ID)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(game)
}

func getGame(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var game models.Game
	err := db.QueryRow("SELECT id, name, active FROM games WHERE id = $1", id).Scan(&game.ID, &game.Name, &game.Active)
	if err == sql.ErrNoRows {
		http.Error(w, "Game not found", http.StatusNotFound)
		return
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(game)
}

func getGamePlayers(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	gameID := vars["id"]

	rows, err := db.Query(`
		SELECT p.id, p.game_id, p.faction_id, f.name, f.color, f.score 
		FROM players p 
		JOIN factions f ON p.faction_id = f.id 
		WHERE p.game_id = $1
	`, gameID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type PlayerWithFaction struct {
		ID        string `json:"id"`
		GameID    string `json:"game_id"`
		FactionID string `json:"faction_id"`
		Faction   struct {
			Name  string `json:"name"`
			Color string `json:"color"`
			Score int    `json:"score"`
		} `json:"faction"`
	}

	var players []PlayerWithFaction
	for rows.Next() {
		var p PlayerWithFaction
		if err := rows.Scan(&p.ID, &p.GameID, &p.FactionID, &p.Faction.Name, &p.Faction.Color, &p.Faction.Score); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		players = append(players, p)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(players)
}

func addPlayer(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	gameID := vars["id"]

	var player models.Player
	if err := json.NewDecoder(r.Body).Decode(&player); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	player.GameID = gameID

	err := db.QueryRow(
		"INSERT INTO players (id, game_id, faction_id) VALUES ($1, $2, $3) RETURNING id",
		player.ID, player.GameID, player.FactionID,
	).Scan(&player.ID)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(player)
}

func removePlayer(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	gameID := vars["id"]
	playerID := vars["playerId"]

	_, err := db.Exec("DELETE FROM players WHERE id = $1 AND game_id = $2", playerID, gameID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func getFactions(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, name, icon, color, score FROM factions ORDER BY id")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var factions []models.Faction
	for rows.Next() {
		var f models.Faction
		if err := rows.Scan(&f.ID, &f.Name, &f.Icon, &f.Color, &f.Score); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		factions = append(factions, f)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(factions)
}

func createFaction(w http.ResponseWriter, r *http.Request) {
	var faction models.Faction
	if err := json.NewDecoder(r.Body).Decode(&faction); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	err := db.QueryRow(
		"INSERT INTO factions (id, name, icon, color, score) VALUES ($1, $2, $3, $4, $5) RETURNING id",
		faction.ID, faction.Name, faction.Icon, faction.Color, faction.Score,
	).Scan(&faction.ID)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(faction)
}

func getObjectives(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(`
		SELECT o.id, o.game_id, o.name, o.type, o.revealed, o.points 
		FROM objectives o 
		ORDER BY o.id
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var objectives []models.Objective
	for rows.Next() {
		var o models.Objective
		if err := rows.Scan(&o.ID, &o.GameID, &o.Name, &o.Type, &o.Revealed, &o.Points); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		objectives = append(objectives, o)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(objectives)
}

func createObjective(w http.ResponseWriter, r *http.Request) {
	var objective models.Objective
	if err := json.NewDecoder(r.Body).Decode(&objective); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	err := db.QueryRow(
		"INSERT INTO objectives (id, game_id, name, type, revealed, points) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id",
		objective.ID, objective.GameID, objective.Name, objective.Type, objective.Revealed, objective.Points,
	).Scan(&objective.ID)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(objective)
}

func revealObjective(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var current models.Objective
	err := db.QueryRow("SELECT id, game_id, name, type, revealed, points FROM objectives WHERE id = $1", id).Scan(
		&current.ID, &current.GameID, &current.Name, &current.Type, &current.Revealed, &current.Points,
	)
	if err == sql.ErrNoRows {
		http.Error(w, "Objective not found", http.StatusNotFound)
		return
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	_, err = db.Exec("UPDATE objectives SET revealed = true WHERE id = $1", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":       id,
		"revealed": true,
	})
}

func getScores(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(`
		SELECT s.id, s.player_id, p.faction_id, s.delta, s.timestamp 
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
		ID        string `json:"id"`
		PlayerID  string `json:"player_id"`
		FactionID string `json:"faction_id"`
		Delta     int    `json:"delta"`
		Timestamp string `json:"timestamp"`
	}

	var scores []ScoreRecord
	for rows.Next() {
		var s ScoreRecord
		var timestamp string
		if err := rows.Scan(&s.ID, &s.PlayerID, &s.FactionID, &s.Delta, &timestamp); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		s.Timestamp = timestamp
		scores = append(scores, s)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(scores)
}

func recordScore(w http.ResponseWriter, r *http.Request) {
	var update models.ScoreUpdate
	if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var factionID string
	err := db.QueryRow("SELECT faction_id FROM players WHERE id = $1", update.PlayerID).Scan(&factionID)
	if err == sql.ErrNoRows {
		http.Error(w, "Player not found", http.StatusNotFound)
		return
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	_, err = db.Exec(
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
