# Database setup for TI Scoreboard

-- Create tables
CREATE TABLE IF NOT EXISTS players (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    score INTEGER DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS scores (
    id SERIAL PRIMARY KEY,
    player_id INTEGER REFERENCES players(id),
    delta INTEGER NOT NULL,
    timestamp TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Insert default players
INSERT INTO players (name, score) VALUES 
    ('Player 1', 0),
    ('Player 2', 0),
    ('Player 3', 0),
    ('Player 4', 0)
ON CONFLICT DO NOTHING;

-- Create index for faster score lookups
CREATE INDEX IF NOT EXISTS idx_scores_player_id ON scores(player_id);
CREATE INDEX IF NOT EXISTS idx_scores_timestamp ON scores(timestamp);