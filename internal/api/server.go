package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/NomadDigita/The-Vagabond/internal/engine/tick"
	"github.com/NomadDigita/The-Vagabond/internal/game/content"
	"github.com/NomadDigita/The-Vagabond/internal/game/seasons"
	"github.com/NomadDigita/The-Vagabond/internal/game/storagecap"
)

type Server struct {
	DB         *sql.DB
	TickEngine *tick.Engine
	BotToken   string
	DemoMode   bool
	Hub        *EventHub
	StartedAt  time.Time
}

func NewServer(db *sql.DB, tickEngine *tick.Engine, botToken string, demoMode bool) *Server {
	return &Server{
		DB:         db,
		TickEngine: tickEngine,
		BotToken:   botToken,
		DemoMode:   demoMode,
		Hub:        NewEventHub(),
		StartedAt:  time.Now().UTC(),
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/healthz", s.handleHealth)
	mux.HandleFunc("/readyz", s.handleReady)
	mux.HandleFunc("/metrics", s.handleMetrics)

	mux.Handle("/api/v1/events", s.Hub)
	mux.HandleFunc("/api/v1/content/catalog", s.handleCatalog)
	mux.HandleFunc("/api/v1/content/roll-gear", s.handleRollGear)
	mux.HandleFunc("/api/v1/seasons/current", s.handleCurrentSeason)
	mux.HandleFunc("/api/v1/player/overview", s.withPlayer(s.handlePlayerOverview))
	mux.HandleFunc("/api/v1/world/map", s.withPlayer(s.handleWorldMap))
	mux.HandleFunc("/api/v1/fleet/roster", s.withPlayer(s.handleFleetRoster))
	mux.HandleFunc("/api/v1/fleet/train", s.withPlayer(s.handleFleetTrain))
	mux.HandleFunc("/api/v1/market/listings", s.withPlayer(s.handleMarketListings))
	mux.HandleFunc("/api/v1/combat/reports", s.withPlayer(s.handleCombatReports))

	mux.Handle("/", spaHandler())

	return withCORS(mux)
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Telegram-Init-Data, X-Demo-User-ID")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type ctxKey string

const playerCtxKey ctxKey = "player_id"

func (s *Server) withPlayer(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		initData := r.Header.Get("X-Telegram-Init-Data")
		if initData != "" && s.BotToken != "" {
			u, err := VerifyTelegramInitData(initData, s.BotToken, 24*time.Hour)
			if err != nil {
				writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid telegram initData"})
				return
			}
			ctx := context.WithValue(r.Context(), playerCtxKey, u.ID)
			next(w, r.WithContext(ctx))
			return
		}

		if s.DemoMode || s.DB == nil {
			demoID := int64(100001)
			if raw := r.Header.Get("X-Demo-User-ID"); raw != "" {
				if parsed, err := strconv.ParseInt(raw, 10, 64); err == nil && parsed > 0 {
					demoID = parsed
				}
			}
			ctx := context.WithValue(r.Context(), playerCtxKey, demoID)
			next(w, r.WithContext(ctx))
			return
		}

		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "missing X-Telegram-Init-Data"})
	}
}

func playerIDFromCtx(ctx context.Context) int64 {
	if v, ok := ctx.Value(playerCtxKey).(int64); ok {
		return v
	}
	return 100001
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("SYSTEM OPERATIONAL"))
}

func (s *Server) handleReady(w http.ResponseWriter, r *http.Request) {
	dbOK := false
	if s.DB != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := s.DB.PingContext(ctx); err == nil {
			dbOK = true
		}
	}

	var startedAt, finishedAt time.Time
	tickIntervalSec := 60
	if s.TickEngine != nil {
		startedAt, finishedAt = s.TickEngine.LastTickStatus()
		if s.TickEngine.TickInterval > 0 {
			tickIntervalSec = int(s.TickEngine.TickInterval.Seconds())
		}
	}

	season, _ := seasons.EnsureActiveSeason(r.Context(), s.DB)
	status := http.StatusOK
	if s.DB != nil && !dbOK {
		status = http.StatusServiceUnavailable
	}

	writeJSON(w, status, map[string]interface{}{
		"status":            map[bool]string{true: "ready", false: "degraded"}[dbOK || s.DB == nil],
		"db_connected":      dbOK,
		"demo_mode":         s.DemoMode || s.DB == nil,
		"uptime_seconds":    int(time.Since(s.StartedAt).Seconds()),
		"tick_interval_sec": tickIntervalSec,
		"last_tick_start":   startedAt,
		"last_tick_done":    finishedAt,
		"sse_clients":       s.Hub.ClientCount(),
		"active_season":     season,
	})
}

func (s *Server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	dbUp := 0
	if s.DB != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := s.DB.PingContext(ctx); err == nil {
			dbUp = 1
		}
	}
	var lastDone int64
	if s.TickEngine != nil {
		_, finishedAt := s.TickEngine.LastTickStatus()
		if !finishedAt.IsZero() {
			lastDone = finishedAt.Unix()
		}
	}
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	fmt.Fprintf(w, "vagabond_uptime_seconds %d\n", int(time.Since(s.StartedAt).Seconds()))
	fmt.Fprintf(w, "vagabond_db_up %d\n", dbUp)
	fmt.Fprintf(w, "vagabond_sse_clients %d\n", s.Hub.ClientCount())
	fmt.Fprintf(w, "vagabond_tick_last_unix %d\n", lastDone)
}

func (s *Server) handleCatalog(w http.ResponseWriter, r *http.Request) {
	cat, err := content.LoadCatalog()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"version":               cat.Version,
		"units":                 content.Units,
		"prefixes":              cat.Prefixes,
		"suffixes":              cat.Suffixes,
		"base_items":            cat.BaseItems,
		"anomalies":             cat.Anomalies,
		"season_themes":         cat.SeasonThemes,
		"procedural_gear_count": cat.CombinationCount(),
	})
}

func (s *Server) handleRollGear(w http.ResponseWriter, r *http.Request) {
	seed := time.Now().UnixNano()
	if raw := r.URL.Query().Get("seed"); raw != "" {
		if parsed, err := strconv.ParseInt(raw, 10, 64); err == nil {
			seed = parsed
		}
	}
	item, err := content.RollProceduralItem(seed)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) handleCurrentSeason(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	season, err := seasons.EnsureActiveSeason(ctx, s.DB)
	if err != nil {
		season = seasons.DefaultSeason()
	}

	var board []seasons.Standing
	if s.DB != nil {
		board, _ = seasons.Leaderboard(ctx, s.DB, season.ID, 25)
	}
	if len(board) == 0 {
		board = []seasons.Standing{
			{Rank: 1, UserID: 100001, Username: "Commander_Vex", Points: 14850, RaidsWon: 29, BossesDamaged: 4},
			{Rank: 2, UserID: 100002, Username: "IronNomad", Points: 11240, RaidsWon: 21, BossesDamaged: 3},
			{Rank: 3, UserID: 100003, Username: "VoidRunner", Points: 9630, RaidsWon: 18, BossesDamaged: 2},
			{Rank: 4, UserID: 100004, Username: "Solaris_Prime", Points: 7410, RaidsWon: 14, BossesDamaged: 2},
		}
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"season":      season,
		"leaderboard": board,
	})
}

func (s *Server) handlePlayerOverview(w http.ResponseWriter, r *http.Request) {
	userID := playerIDFromCtx(r.Context())
	ctx := r.Context()

	if s.DB == nil {
		writeJSON(w, http.StatusOK, demoOverview(userID))
		return
	}

	var username, faction, campID, campName, region string
	var campLevel, x, y int
	err := s.DB.QueryRowContext(ctx, `
		SELECT COALESCE(NULLIF(u.username, ''), u.first_name, 'Survivor'),
		       COALESCE(u.faction, 'wanderer'),
		       e.id, e.name, e.level, c.x, c.y, c.region
		FROM users u
		JOIN encampments e ON e.user_id = u.telegram_id
		JOIN coordinates c ON c.id = e.coordinate_id
		WHERE u.telegram_id = $1
		LIMIT 1`, userID).Scan(&username, &faction, &campID, &campName, &campLevel, &x, &y, &region)
	if err != nil {
		writeJSON(w, http.StatusOK, demoOverview(userID))
		return
	}

	var scrap, metal, crystal, rations, electricity, dollars float64
	_ = s.DB.QueryRowContext(ctx, `
		SELECT scrap, metal, crystal, rations, electricity, dollars
		FROM resources WHERE encampment_id = $1`, campID).Scan(&scrap, &metal, &crystal, &rations, &electricity, &dollars)

	capVal := storagecap.CapFor(ctx, s.DB, campID)

	var weatherType string
	_ = s.DB.QueryRowContext(ctx, `
		SELECT event_type FROM world_events
		WHERE expires_at > CURRENT_TIMESTAMP
		ORDER BY created_at DESC LIMIT 1`).Scan(&weatherType)
	if weatherType == "" {
		weatherType = "Clear Skies"
	}

	var unread int
	_ = s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM notifications WHERE user_id = $1 AND is_sent = FALSE`, userID).Scan(&unread)

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"user_id":     userID,
		"username":    username,
		"faction":     faction,
		"encampment":  map[string]interface{}{"id": campID, "name": campName, "level": campLevel, "x": x, "y": y, "region": region},
		"storage_cap": capVal,
		"resources": map[string]float64{
			"scrap":       scrap,
			"metal":       metal,
			"crystal":     crystal,
			"rations":     rations,
			"electricity": electricity,
			"dollars":     dollars,
		},
		"weather":              weatherType,
		"unread_notifications": unread,
		"demo":                 false,
	})
}

func demoOverview(userID int64) map[string]interface{} {
	return map[string]interface{}{
		"user_id":  userID,
		"username": "Commander_Vex",
		"faction":  "Vanguard",
		"encampment": map[string]interface{}{
			"id":     "demo-camp-01",
			"name":   "Bastion Zero",
			"level":  7,
			"x":      240,
			"y":      315,
			"region": "Africa",
		},
		"storage_cap": 25000.0,
		"resources": map[string]float64{
			"scrap":       8420,
			"metal":       5310,
			"crystal":     640,
			"rations":     4190,
			"electricity": 2880,
			"dollars":     12500,
		},
		"weather":              "Ion Storm (+15% Energy)",
		"unread_notifications": 2,
		"demo":                 true,
	}
}

func (s *Server) handleWorldMap(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if s.DB == nil {
		cat, _ := content.LoadCatalog()
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"player": map[string]interface{}{"x": 240, "y": 315, "radar_range": 420, "region": "Africa"},
			"nodes": []map[string]interface{}{
				{"id": "ai-1", "name": "Ironclad Directive", "kind": "ai_faction", "x": 380, "y": 290, "level": 6, "region": "Africa"},
				{"id": "ai-2", "name": "Sandrunner Clan", "kind": "ai_faction", "x": 140, "y": 460, "level": 3, "region": "Africa"},
				{"id": "nest-1", "name": "Rogue Drone Nest Alpha", "kind": "rogue_nest", "x": 295, "y": 195, "level": 5, "region": "Africa"},
				{"id": "boss-1", "name": "Leviathan Siege Core", "kind": "world_boss", "x": -120, "y": 210, "level": 12, "region": "Europe"},
			},
			"anomalies": cat.Anomalies,
			"active_raids": []map[string]interface{}{
				{"id": "raid-demo-1", "from_x": 240, "from_y": 315, "to_x": 295, "to_y": 195, "state": "marching", "target_name": "Rogue Drone Nest Alpha"},
			},
		})
		return
	}

	userID := playerIDFromCtx(ctx)
	var px, py int
	var region string
	_ = s.DB.QueryRowContext(ctx, `
		SELECT c.x, c.y, c.region
		FROM encampments e
		JOIN coordinates c ON c.id = e.coordinate_id
		WHERE e.user_id = $1 LIMIT 1`, userID).Scan(&px, &py, &region)

	rows, err := s.DB.QueryContext(ctx, `
		SELECT e.id, e.name, e.level, e.is_ai_faction, c.x, c.y, c.region
		FROM encampments e
		JOIN coordinates c ON c.id = e.coordinate_id
		WHERE e.user_id <> $1
		LIMIT 60`, userID)
	var nodes []map[string]interface{}
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var id, name, reg string
			var lvl, nx, ny int
			var isAI bool
			if rows.Scan(&id, &name, &lvl, &isAI, &nx, &ny, &reg) == nil {
				kind := "outpost"
				if isAI {
					kind = "ai_faction"
				}
				nodes = append(nodes, map[string]interface{}{
					"id": id, "name": name, "kind": kind, "x": nx, "y": ny, "level": lvl, "region": reg,
				})
			}
		}
	}

	cat, _ := content.LoadCatalog()
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"player":       map[string]interface{}{"x": px, "y": py, "radar_range": 400, "region": region},
		"nodes":        nodes,
		"anomalies":    cat.Anomalies,
		"active_raids": []interface{}{},
	})
}

func (s *Server) handleFleetRoster(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := playerIDFromCtx(ctx)

	counts := map[string]int{
		"soldiers": 120, "drones": 45, "scouts": 18, "mechs": 14,
		"destroyers": 6, "bombers": 4, "liberators": 2, "battlecruisers": 1,
	}

	if s.DB != nil {
		var campID string
		if err := s.DB.QueryRowContext(ctx, "SELECT id FROM encampments WHERE user_id = $1 LIMIT 1", userID).Scan(&campID); err == nil {
			var soldiers, mechs, buggies, drones, scouts, destroyers, bombers, liberators, battlecruisers, deathstars int
			_ = s.DB.QueryRowContext(ctx, `
				SELECT COALESCE(soldiers,0), COALESCE(mechs,0), COALESCE(buggies,0),
				       COALESCE(drones,0), COALESCE(scouts,0), COALESCE(destroyers,0),
				       COALESCE(bombers,0), COALESCE(liberators,0), COALESCE(battlecruisers,0),
				       COALESCE(deathstars,0)
				FROM workshop_inventory WHERE encampment_id = $1`, campID).Scan(
				&soldiers, &mechs, &buggies, &drones, &scouts, &destroyers, &bombers, &liberators, &battlecruisers, &deathstars,
			)
			counts = map[string]int{
				"soldiers": soldiers, "mechs": mechs, "buggies": buggies,
				"drones": drones, "scouts": scouts, "destroyers": destroyers,
				"bombers": bombers, "liberators": liberators, "battlecruisers": battlecruisers,
				"deathstars": deathstars,
			}
		}
	}

	type unitView struct {
		content.Unit
		Owned int `json:"owned"`
	}
	roster := make([]unitView, 0, len(content.Units))
	for _, u := range content.Units {
		roster = append(roster, unitView{Unit: u, Owned: counts[u.Column]})
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"roster": roster})
}

func (s *Server) handleFleetTrain(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST required"})
		return
	}
	var req struct {
		UnitKey  string `json:"unit_key"`
		Quantity int    `json:"quantity"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Quantity <= 0 || req.Quantity > 1000 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid unit_key or quantity (1-1000)"})
		return
	}

	var target *content.Unit
	for i := range content.Units {
		if strings.EqualFold(content.Units[i].Key, req.UnitKey) {
			target = &content.Units[i]
			break
		}
	}
	if target == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "unknown unit_key"})
		return
	}

	if s.DB == nil {
		s.Hub.Broadcast("fleet_trained", map[string]interface{}{"unit_key": target.Key, "quantity": req.Quantity})
		writeJSON(w, http.StatusOK, map[string]interface{}{"status": "trained_demo", "unit": target.Title, "quantity": req.Quantity})
		return
	}

	userID := playerIDFromCtx(r.Context())
	ctx := r.Context()
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "db transaction failed"})
		return
	}
	defer tx.Rollback()

	var campID string
	if err := tx.QueryRowContext(ctx, "SELECT id FROM encampments WHERE user_id = $1 LIMIT 1", userID).Scan(&campID); err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "encampment not found"})
		return
	}

	var scrap, metal, crystal, rations, electricity float64
	if err := tx.QueryRowContext(ctx, `
		SELECT scrap, metal, crystal, rations, electricity
		FROM resources WHERE encampment_id = $1 FOR UPDATE`, campID).Scan(&scrap, &metal, &crystal, &rations, &electricity); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "resources lookup failed"})
		return
	}

	needMetal := target.Cost["metal"] * float64(req.Quantity)
	needCrystal := target.Cost["crystal"] * float64(req.Quantity)
	needScrap := target.Cost["scrap"] * float64(req.Quantity)
	needRations := target.Cost["rations"] * float64(req.Quantity)
	needElec := target.Cost["electricity"] * float64(req.Quantity)

	if metal < needMetal || crystal < needCrystal || scrap < needScrap || rations < needRations || electricity < needElec {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "insufficient resources"})
		return
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE resources
		SET scrap = scrap - $1, metal = metal - $2, crystal = crystal - $3, rations = rations - $4, electricity = electricity - $5
		WHERE encampment_id = $6`, needScrap, needMetal, needCrystal, needRations, needElec, campID); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to deduct resources"})
		return
	}

	allowedCols := map[string]bool{
		"scouts": true, "battlecruisers": true, "deathstars": true, "liberators": true,
		"soldiers": true, "mechs": true, "buggies": true, "drones": true,
		"destroyers": true, "bombers": true,
	}
	if !allowedCols[target.Column] {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unit cannot be trained via workshop API"})
		return
	}

	query := fmt.Sprintf("UPDATE workshop_inventory SET %s = COALESCE(%s, 0) + $1 WHERE encampment_id = $2", target.Column, target.Column)
	if _, err := tx.ExecContext(ctx, query, req.Quantity, campID); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to update workshop_inventory"})
		return
	}

	if err := tx.Commit(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "commit failed"})
		return
	}

	s.Hub.Broadcast("fleet_trained", map[string]interface{}{"user_id": userID, "unit_key": target.Key, "quantity": req.Quantity})
	writeJSON(w, http.StatusOK, map[string]interface{}{"status": "trained", "unit": target.Title, "quantity": req.Quantity})
}

func (s *Server) handleMarketListings(w http.ResponseWriter, r *http.Request) {
	if s.DB == nil {
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"listings": []map[string]interface{}{
				{"id": "mkt-1", "seller": "IronNomad", "resource": "metal", "amount": 2500, "price_dollars": 1800},
				{"id": "mkt-2", "seller": "VoidRunner", "resource": "crystal", "amount": 120, "price_dollars": 4200},
				{"id": "mkt-3", "seller": "Solaris_Prime", "resource": "rations", "amount": 3000, "price_dollars": 950},
			},
		})
		return
	}

	rows, err := s.DB.QueryContext(r.Context(), `
		SELECT m.id, COALESCE(NULLIF(u.username,''), u.first_name, 'Trader'), m.resource_type, m.quantity, m.price_per_unit
		FROM market_listings m
		JOIN users u ON u.telegram_id = m.seller_id
		WHERE m.status = 'active'
		ORDER BY m.created_at DESC
		LIMIT 30`)
	var out []map[string]interface{}
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var id, seller, res string
			var qty, price float64
			if rows.Scan(&id, &seller, &res, &qty, &price) == nil {
				out = append(out, map[string]interface{}{
					"id": id, "seller": seller, "resource": res, "amount": qty, "price_dollars": qty * price,
				})
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"listings": out})
}

func (s *Server) handleCombatReports(w http.ResponseWriter, r *http.Request) {
	if s.DB == nil {
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"reports": []map[string]interface{}{
				{"id": "rep-1", "title": "Victory at Rogue Drone Nest Alpha", "loot": "+1,420 Metal, +95 Crystal", "timestamp": time.Now().UTC().Add(-12 * time.Minute)},
				{"id": "rep-2", "title": "Scout Recon: Ironclad Directive", "loot": "Radar lock established [380, 290]", "timestamp": time.Now().UTC().Add(-45 * time.Minute)},
			},
		})
		return
	}

	userID := playerIDFromCtx(r.Context())
	rows, err := s.DB.QueryContext(r.Context(), `
		SELECT id, message, created_at
		FROM notifications
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT 20`, userID)
	var out []map[string]interface{}
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var id, msg string
			var ts time.Time
			if rows.Scan(&id, &msg, &ts) == nil {
				out = append(out, map[string]interface{}{"id": id, "title": msg, "timestamp": ts})
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"reports": out})
}
