package models

type User struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type Game struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Active bool   `json:"active"`
}

type Player struct {
	ID        string `json:"id"`
	GameID    string `json:"game_id"`
	FactionID string `json:"faction_id"`
}

type Faction struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Icon  string `json:"icon"`
	Color string `json:"color"`
	Score int    `json:"score"`
}

type Objective struct {
	ID       string `json:"id"`
	GameID   string `json:"game_id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Revealed bool   `json:"revealed"`
	Points   int    `json:"points"`
}

type PointsSource struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Type   string `json:"type"`
	Points int    `json:"points"`
	GameID string `json:"game_id"`
}

type ScoreUpdate struct {
	PlayerID  int   `json:"player_id"`
	Delta     int   `json:"delta"`
	Timestamp int64 `json:"timestamp"`
}
