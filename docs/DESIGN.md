# TI Scoreboard Design

TI scoreboard is meant to be a virtual scoreboard for games of Twilight Imperium. Later it might be extended to be useful in other games.

## Interface

The frontend designed with two modes of interaction: big screen and little screen. 
Big screen is (ideally) a TV or large monitor. It'll be showing player scores and objectives. It will probably have a few 'pages' of info that it will carousel through. 
Little screen is how changes are input. Usually this will be a phone or laptop / tablet. A player (or multiple players, or each player) will input changes when points are scored or objectives revealed. 

## Entities

### User

A user has a UUID. 
A user has a username / password. Both can be changed.
A user can create a game, or join a created game.
A user can also leave a game.

**Properties:**
- `id` - UUID
- `username` - string
- `password` - string

---

**Endpoints:**
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/users` | List all users |
| POST | `/api/users` | Create a new user |
| GET | `/api/users/{id}` | Get a specific user |


### Game

A game contains players. Each player represents a faction in the game.
A game has a last_active field, which represents when any activity was last recorded for the game.
A game has a round counter, which represents the number of elapsed game rounds. 

**Properties:**
- `id` - UUID
- `name` - string
- `last_active` - dateTime
- `round` - integer

---

**Endpoints:**
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/games` | List all games |
| POST | `/api/games` | Create a new game |
| GET | `/api/games/{id}` | Get a specific game |
| GET | `/api/games/{id}/players` | List players in a game |
| POST | `/api/games/{id}/players` | Add a player to a game |
| DELETE | `/api/games/{id}/players/{playerId}` | Remove a player from a game |
---

### Player

Each player in a game has an ID (probably just 1-8) and in the database is keyed to the game ID.
Each player has a faction, a player color, and a score. 
A user is not a player, as one user can manage multiple players across each game.

**Properties:**
- `id` - UUID
- `game_id` - UUID
- `faction_id` - UUID
- `score` - integer
- `color` - string

---

### Faction

A faction has a name, and an icon.
Factions are independent of any game and will be pre-poulated into the database. 

**Properties:**
- `id` - UUID
- `name` - string
- `icon` - string

---

### Objective

Objectives have a name, a type (public / private), and function as points sources.

**Properties:**
- `id` - UUID
- `game_id` - UUID
- `name` - string
- `type` - string (public/private)
- `revealed` - boolean
- `points` - integer

---

### PointsSource

Points sources are anywhere a player can earn points. 
Objectives, laws, and strategies are points sources.

**Properties:**
- `id` - UUID
- `name` - string
- `type` - string
- `points` - integer
- `game_id` - UUID

---

### ScoreUpdate

**Properties:**
- `player_id` - integer
- `delta` - integer
- `timestamp` - integer (Unix timestamp)

## Endpoints



---

### Factions

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/factions` | List all factions |
| POST | `/api/factions` | Create a new faction |

---

### Objectives

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/objectives` | List all objectives |
| POST | `/api/objectives` | Create a new objective |
| POST | `/api/objectives/{id}/reveal` | Reveal an objective |

---

### Scores

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/scores` | List recent score updates |
| POST | `/api/scores` | Record a score update |
