CREATE TABLE IF NOT EXISTS game_seasons (
    id SERIAL PRIMARY KEY,
    season_number INT NOT NULL UNIQUE,
    theme_key VARCHAR(64) NOT NULL,
    title VARCHAR(128) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    modifiers_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    starts_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    ends_at TIMESTAMP WITH TIME ZONE NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE IF NOT EXISTS season_standings (
    season_id INT NOT NULL REFERENCES game_seasons(id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL REFERENCES users(telegram_id) ON DELETE CASCADE,
    points BIGINT NOT NULL DEFAULT 0,
    raids_won INT NOT NULL DEFAULT 0,
    bosses_damaged INT NOT NULL DEFAULT 0,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (season_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_season_standings_points ON season_standings(season_id, points DESC);

CREATE TABLE IF NOT EXISTS sector_anomalies (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    anomaly_key VARCHAR(64) NOT NULL,
    x INT NOT NULL,
    y INT NOT NULL,
    region VARCHAR(32) NOT NULL DEFAULT 'Africa',
    danger INT NOT NULL DEFAULT 1,
    discovered_by BIGINT REFERENCES users(telegram_id) ON DELETE SET NULL,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_sector_anomalies_expires ON sector_anomalies(expires_at);
