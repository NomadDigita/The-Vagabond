package seasons

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/NomadDigita/The-Vagabond/internal/game/content"
)

type Season struct {
	ID           int                `json:"id"`
	SeasonNumber int                `json:"season_number"`
	ThemeKey     string             `json:"theme_key"`
	Title        string             `json:"title"`
	Description  string             `json:"description"`
	Modifiers    map[string]float64 `json:"modifiers"`
	StartsAt     time.Time          `json:"starts_at"`
	EndsAt       time.Time          `json:"ends_at"`
	IsActive     bool               `json:"is_active"`
}

type Standing struct {
	Rank          int    `json:"rank"`
	UserID        int64  `json:"user_id"`
	Username      string `json:"username"`
	Points        int64  `json:"points"`
	RaidsWon      int    `json:"raids_won"`
	BossesDamaged int    `json:"bosses_damaged"`
}

func DefaultSeason() Season {
	cat, err := content.LoadCatalog()
	theme := content.SeasonThemeDef{
		Key:          "ash_and_iron",
		Title:        "Season I: Ash & Iron",
		Description:  "Heavy armor and salvage operations rule the wasteland.",
		Modifiers:    map[string]float64{"metal_prod_pct": 0.15, "salvage_pct": 0.20},
		DurationDays: 30,
	}
	if err == nil && len(cat.SeasonThemes) > 0 {
		theme = cat.SeasonThemes[0]
	}
	now := time.Now().UTC()
	return Season{
		ID:           1,
		SeasonNumber: 1,
		ThemeKey:     theme.Key,
		Title:        theme.Title,
		Description:  theme.Description,
		Modifiers:    theme.Modifiers,
		StartsAt:     now,
		EndsAt:       now.Add(time.Duration(theme.DurationDays) * 24 * time.Hour),
		IsActive:     true,
	}
}

func EnsureActiveSeason(ctx context.Context, db *sql.DB) (Season, error) {
	if db == nil {
		return DefaultSeason(), nil
	}

	var s Season
	var modRaw []byte
	err := db.QueryRowContext(ctx, `
		SELECT id, season_number, theme_key, title, description, modifiers_json, starts_at, ends_at, is_active
		FROM game_seasons
		WHERE is_active = TRUE
		ORDER BY season_number DESC
		LIMIT 1`).Scan(&s.ID, &s.SeasonNumber, &s.ThemeKey, &s.Title, &s.Description, &modRaw, &s.StartsAt, &s.EndsAt, &s.IsActive)
	if err == nil {
		_ = json.Unmarshal(modRaw, &s.Modifiers)
		if time.Now().UTC().Before(s.EndsAt) {
			return s, nil
		}
		_, _ = db.ExecContext(ctx, "UPDATE game_seasons SET is_active = FALSE WHERE id = $1", s.ID)
	} else if err != sql.ErrNoRows {
		return DefaultSeason(), err
	}

	var maxNum int
	_ = db.QueryRowContext(ctx, "SELECT COALESCE(MAX(season_number), 0) FROM game_seasons").Scan(&maxNum)
	nextNum := maxNum + 1

	cat, catErr := content.LoadCatalog()
	theme := content.SeasonThemeDef{
		Key:          "ash_and_iron",
		Title:        "Season I: Ash & Iron",
		Description:  "Heavy armor and salvage operations rule the wasteland.",
		Modifiers:    map[string]float64{"metal_prod_pct": 0.15, "salvage_pct": 0.20},
		DurationDays: 30,
	}
	if catErr == nil && len(cat.SeasonThemes) > 0 {
		theme = cat.SeasonThemes[(nextNum-1)%len(cat.SeasonThemes)]
	}
	if theme.DurationDays <= 0 {
		theme.DurationDays = 30
	}

	modBytes, _ := json.Marshal(theme.Modifiers)
	starts := time.Now().UTC()
	ends := starts.Add(time.Duration(theme.DurationDays) * 24 * time.Hour)

	err = db.QueryRowContext(ctx, `
		INSERT INTO game_seasons (season_number, theme_key, title, description, modifiers_json, starts_at, ends_at, is_active)
		VALUES ($1, $2, $3, $4, $5, $6, $7, TRUE)
		ON CONFLICT (season_number) DO UPDATE SET is_active = TRUE
		RETURNING id, season_number, theme_key, title, description, starts_at, ends_at, is_active`,
		nextNum, theme.Key, theme.Title, theme.Description, modBytes, starts, ends,
	).Scan(&s.ID, &s.SeasonNumber, &s.ThemeKey, &s.Title, &s.Description, &s.StartsAt, &s.EndsAt, &s.IsActive)
	if err != nil {
		return DefaultSeason(), err
	}
	s.Modifiers = theme.Modifiers
	return s, nil
}

func AwardPoints(ctx context.Context, db *sql.DB, userID int64, points int64, raidsWonDelta int, bossDelta int) error {
	if db == nil || userID <= 0 || (points == 0 && raidsWonDelta == 0 && bossDelta == 0) {
		return nil
	}
	season, err := EnsureActiveSeason(ctx, db)
	if err != nil {
		return err
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO season_standings (season_id, user_id, points, raids_won, bosses_damaged, updated_at)
		VALUES ($1, $2, $3, $4, $5, CURRENT_TIMESTAMP)
		ON CONFLICT (season_id, user_id) DO UPDATE SET
			points = season_standings.points + EXCLUDED.points,
			raids_won = season_standings.raids_won + EXCLUDED.raids_won,
			bosses_damaged = season_standings.bosses_damaged + EXCLUDED.bosses_damaged,
			updated_at = CURRENT_TIMESTAMP`,
		season.ID, userID, points, raidsWonDelta, bossDelta,
	)
	return err
}

func Leaderboard(ctx context.Context, db *sql.DB, seasonID int, limit int) ([]Standing, error) {
	if db == nil {
		return nil, nil
	}
	if limit <= 0 || limit > 100 {
		limit = 25
	}
	rows, err := db.QueryContext(ctx, `
		SELECT s.user_id, COALESCE(NULLIF(u.username, ''), u.first_name, 'Survivor'), s.points, s.raids_won, s.bosses_damaged
		FROM season_standings s
		JOIN users u ON u.telegram_id = s.user_id
		WHERE s.season_id = $1
		ORDER BY s.points DESC, s.raids_won DESC
		LIMIT $2`, seasonID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Standing
	rank := 1
	for rows.Next() {
		var st Standing
		if err := rows.Scan(&st.UserID, &st.Username, &st.Points, &st.RaidsWon, &st.BossesDamaged); err != nil {
			continue
		}
		st.Rank = rank
		rank++
		out = append(out, st)
	}
	return out, nil
}
