package schema

func Statements() []string {
	return []string{
		`CREATE TABLE IF NOT EXISTS users (
			telegram_id BIGINT PRIMARY KEY,
			username VARCHAR(255) DEFAULT '',
			first_name VARCHAR(255) DEFAULT '',
			state VARCHAR(50) DEFAULT 'onboarding',
			faction VARCHAR(50) DEFAULT '',
			premium_until TIMESTAMP WITH TIME ZONE,
			registered_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
			last_active TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		);`,

		`ALTER TABLE users ADD COLUMN IF NOT EXISTS description TEXT DEFAULT '';`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS notify_on_raid BOOLEAN DEFAULT TRUE;`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS notify_on_storage_full BOOLEAN DEFAULT TRUE;`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS referred_by BIGINT;`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS referral_code VARCHAR(20);`,

		`CREATE TABLE IF NOT EXISTS user_mutes (
			muter_id BIGINT NOT NULL REFERENCES users(telegram_id) ON DELETE CASCADE,
			muted_id BIGINT NOT NULL REFERENCES users(telegram_id) ON DELETE CASCADE,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY (muter_id, muted_id)
		);`,

		`CREATE TABLE IF NOT EXISTS event_log (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			message TEXT NOT NULL,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		);`,

		`CREATE TABLE IF NOT EXISTS feedback_submissions (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id BIGINT NOT NULL REFERENCES users(telegram_id) ON DELETE CASCADE,
			message TEXT NOT NULL,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		);`,

		`ALTER TABLE users ADD COLUMN IF NOT EXISTS idle_miner_notifications BOOLEAN DEFAULT FALSE;`,

		`CREATE TABLE IF NOT EXISTS coordinates (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			x INT NOT NULL,
			y INT NOT NULL,
			biome VARCHAR(50) NOT NULL,
			danger_level INT DEFAULT 1,
			region VARCHAR(50) NOT NULL,
			terrain VARCHAR(50) NOT NULL,
			CONSTRAINT unique_coordinates UNIQUE (x, y)
		);`,

		`CREATE INDEX IF NOT EXISTS idx_coordinates_xy ON coordinates(x, y);`,

		`CREATE TABLE IF NOT EXISTS encampments (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id BIGINT UNIQUE NOT NULL REFERENCES users(telegram_id) ON DELETE CASCADE,
			name VARCHAR(255) NOT NULL,
			coordinate_id UUID NOT NULL REFERENCES coordinates(id),
			level INT DEFAULT 1,
			established_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		);`,

		`ALTER TABLE encampments ADD COLUMN IF NOT EXISTS auto_scan_enabled BOOLEAN DEFAULT FALSE;`,
		`ALTER TABLE encampments ADD COLUMN IF NOT EXISTS extension_lvl INT DEFAULT 0;`,
		`ALTER TABLE encampments ADD COLUMN IF NOT EXISTS orbital_buff_until TIMESTAMP WITH TIME ZONE;`,
		`ALTER TABLE encampments ADD COLUMN IF NOT EXISTS last_teleport_at TIMESTAMP WITH TIME ZONE;`,
		`ALTER TABLE encampments ADD COLUMN IF NOT EXISTS last_sunlight_at TIMESTAMP WITH TIME ZONE;`,

		`ALTER TABLE encampments ADD COLUMN IF NOT EXISTS prestige_level INT NOT NULL DEFAULT 0;`,
		`ALTER TABLE encampments ADD COLUMN IF NOT EXISTS prestige_bonus_pct DOUBLE PRECISION NOT NULL DEFAULT 0;`,

		`CREATE TABLE IF NOT EXISTS resources (
			encampment_id UUID PRIMARY KEY REFERENCES encampments(id) ON DELETE CASCADE,
			scrap DOUBLE PRECISION DEFAULT 0.00,
			rations DOUBLE PRECISION DEFAULT 0.00,
			electricity DOUBLE PRECISION DEFAULT 0.00,
			neuro_cores DOUBLE PRECISION DEFAULT 0.00,
			metal DOUBLE PRECISION DEFAULT 0.00,
			crystal DOUBLE PRECISION DEFAULT 0.00,
			hydrogen DOUBLE PRECISION DEFAULT 0.00,
			dollars DOUBLE PRECISION DEFAULT 0.00,
			ether DOUBLE PRECISION DEFAULT 0.00,
			last_mined_at TIMESTAMP WITH TIME ZONE,
			last_ticked_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		);`,

		`DO $$
		BEGIN
			IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='resources' AND column_name='energy')
			   AND NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='resources' AND column_name='electricity') THEN
				ALTER TABLE resources RENAME COLUMN energy TO electricity;
			END IF;
			IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='resources' AND column_name='steel')
			   AND NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='resources' AND column_name='metal') THEN
				ALTER TABLE resources RENAME COLUMN steel TO metal;
			END IF;
			IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='resources' AND column_name='uranium')
			   AND NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='resources' AND column_name='crystal') THEN
				ALTER TABLE resources RENAME COLUMN uranium TO crystal;
			END IF;
		END $$;`,

		`DO $$
		BEGIN
			IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='resources' AND column_name='iron') THEN
				UPDATE resources SET metal = metal + COALESCE(iron, 0) + COALESCE(oil, 0);
				ALTER TABLE resources DROP COLUMN IF EXISTS iron;
				ALTER TABLE resources DROP COLUMN IF EXISTS oil;
			END IF;
			IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='resources' AND column_name='diamond') THEN
				UPDATE resources SET crystal = crystal + COALESCE(diamond, 0) + COALESCE(gold, 0) + COALESCE(silver, 0);
				ALTER TABLE resources DROP COLUMN IF EXISTS diamond;
				ALTER TABLE resources DROP COLUMN IF EXISTS gold;
				ALTER TABLE resources DROP COLUMN IF EXISTS silver;
			END IF;
		END $$;`,

		`ALTER TABLE resources ADD COLUMN IF NOT EXISTS ether DOUBLE PRECISION DEFAULT 0.00;`,
		`ALTER TABLE resources ADD COLUMN IF NOT EXISTS neuro_cores DOUBLE PRECISION DEFAULT 0.00;`,

		`CREATE UNIQUE INDEX IF NOT EXISTS idx_users_referral_code ON users(referral_code) WHERE referral_code IS NOT NULL;`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS referral_tier_claimed INT DEFAULT 0;`,

		`CREATE TABLE IF NOT EXISTS modules (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			encampment_id UUID NOT NULL REFERENCES encampments(id) ON DELETE CASCADE,
			type VARCHAR(50) NOT NULL,
			level INT DEFAULT 1,
			is_upgrading BOOLEAN DEFAULT FALSE,
			upgrade_ready_at TIMESTAMP WITH TIME ZONE,
			CONSTRAINT unique_camp_module UNIQUE (encampment_id, type)
		);`,

		`CREATE TABLE IF NOT EXISTS workshop_inventory (
			encampment_id UUID PRIMARY KEY REFERENCES encampments(id) ON DELETE CASCADE,
			fusion_tanks INT DEFAULT 0,
			nuclear_shields INT DEFAULT 0,
			soldiers INT DEFAULT 0,
			drones INT DEFAULT 0,
			jets INT DEFAULT 0,
			mechs INT DEFAULT 0,
			nukes INT DEFAULT 0,
			buggies INT DEFAULT 0,
			ships INT DEFAULT 0,
			haulers INT DEFAULT 0,
			tankers INT DEFAULT 0,
			rigs INT DEFAULT 0
		);`,

		`ALTER TABLE workshop_inventory ADD COLUMN IF NOT EXISTS miners INT DEFAULT 1;`,
		`ALTER TABLE workshop_inventory ADD COLUMN IF NOT EXISTS buggies INT DEFAULT 0;`,
		`ALTER TABLE workshop_inventory ADD COLUMN IF NOT EXISTS ships INT DEFAULT 0;`,
		`ALTER TABLE workshop_inventory ADD COLUMN IF NOT EXISTS jets INT DEFAULT 0;`,
		`ALTER TABLE workshop_inventory ADD COLUMN IF NOT EXISTS haulers INT DEFAULT 0;`,
		`ALTER TABLE workshop_inventory ADD COLUMN IF NOT EXISTS tankers INT DEFAULT 0;`,
		`ALTER TABLE workshop_inventory ADD COLUMN IF NOT EXISTS rigs INT DEFAULT 0;`,
		`ALTER TABLE workshop_inventory ADD COLUMN IF NOT EXISTS destroyers INT DEFAULT 0;`,
		`ALTER TABLE workshop_inventory ADD COLUMN IF NOT EXISTS bombers INT DEFAULT 0;`,
		`ALTER TABLE workshop_inventory ADD COLUMN IF NOT EXISTS scouts INT DEFAULT 0;`,
		`ALTER TABLE workshop_inventory ADD COLUMN IF NOT EXISTS battlecruisers INT DEFAULT 0;`,
		`ALTER TABLE workshop_inventory ADD COLUMN IF NOT EXISTS deathstars INT DEFAULT 0;`,

		`CREATE TABLE IF NOT EXISTS active_mining_queues (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			encampment_id UUID NOT NULL REFERENCES encampments(id) ON DELETE CASCADE,
			resource_type VARCHAR(50) NOT NULL,
			miners_assigned INT DEFAULT 1,
			started_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
			ready_at TIMESTAMP WITH TIME ZONE NOT NULL,
			is_completed BOOLEAN DEFAULT FALSE
		);`,

		`CREATE TABLE IF NOT EXISTS raids (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			attacker_id UUID NOT NULL REFERENCES encampments(id) ON DELETE CASCADE,
			defender_id UUID REFERENCES encampments(id) ON DELETE CASCADE,
			state VARCHAR(50) NOT NULL,
			resolve_time TIMESTAMP WITH TIME ZONE NOT NULL,
			round_number INT DEFAULT 0,
			attacker_rations DOUBLE PRECISION DEFAULT 100.0,
			attacker_ammo DOUBLE PRECISION DEFAULT 100.0,
			attacker_losses INT DEFAULT 0,
			defender_losses INT DEFAULT 0
		);`,

		`ALTER TABLE raids ADD COLUMN IF NOT EXISTS stolen_scrap DOUBLE PRECISION DEFAULT 0.00;`,
		`ALTER TABLE raids ADD COLUMN IF NOT EXISTS created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP;`,
		`ALTER TABLE raids ADD COLUMN IF NOT EXISTS stolen_metal DOUBLE PRECISION DEFAULT 0.00;`,
		`ALTER TABLE raids ADD COLUMN IF NOT EXISTS stolen_crystal DOUBLE PRECISION DEFAULT 0.00;`,
		`ALTER TABLE raids ADD COLUMN IF NOT EXISTS base_march_minutes DOUBLE PRECISION DEFAULT 15.0;`,
		`ALTER TABLE raids ADD COLUMN IF NOT EXISTS attacker_electricity DOUBLE PRECISION DEFAULT 100.0;`,
		`ALTER TABLE raids ADD COLUMN IF NOT EXISTS attacker_logistics DOUBLE PRECISION DEFAULT 100.0;`,
		`ALTER TABLE raids ADD COLUMN IF NOT EXISTS stolen_rations DOUBLE PRECISION DEFAULT 0.0;`,
		`ALTER TABLE raids ADD COLUMN IF NOT EXISTS stolen_electricity DOUBLE PRECISION DEFAULT 0.0;`,
		`ALTER TABLE raids ADD COLUMN IF NOT EXISTS stolen_hydrogen DOUBLE PRECISION DEFAULT 0.0;`,
		`ALTER TABLE raids ADD COLUMN IF NOT EXISTS stolen_neuro_cores DOUBLE PRECISION DEFAULT 0.0;`,
		`ALTER TABLE raids ADD COLUMN IF NOT EXISTS stolen_dollars DOUBLE PRECISION DEFAULT 0.0;`,

		`CREATE TABLE IF NOT EXISTS raid_forces (
			raid_id UUID PRIMARY KEY REFERENCES raids(id) ON DELETE CASCADE,
			hero_id UUID,
			soldiers_mobilized INT DEFAULT 0,
			mechs_mobilized INT DEFAULT 0,
			buggies_mobilized INT DEFAULT 0,
			route_type VARCHAR(50) DEFAULT 'direct'
		);`,

		`ALTER TABLE raid_forces ADD COLUMN IF NOT EXISTS destroyers_mobilized INT DEFAULT 0;`,
		`ALTER TABLE raid_forces ADD COLUMN IF NOT EXISTS bombers_mobilized INT DEFAULT 0;`,
		`ALTER TABLE raid_forces ADD COLUMN IF NOT EXISTS battlecruisers_mobilized INT DEFAULT 0;`,
		`ALTER TABLE raid_forces ADD COLUMN IF NOT EXISTS deathstars_mobilized INT DEFAULT 0;`,
		`ALTER TABLE raid_forces ADD COLUMN IF NOT EXISTS ships_mobilized INT DEFAULT 0;`,
		`ALTER TABLE raid_forces ADD COLUMN IF NOT EXISTS jets_mobilized INT DEFAULT 0;`,
		`ALTER TABLE raid_forces ADD COLUMN IF NOT EXISTS nukes_mobilized INT DEFAULT 0;`,
		`ALTER TABLE raid_forces ADD COLUMN IF NOT EXISTS haulers_mobilized INT DEFAULT 0;`,
		`ALTER TABLE raid_forces ADD COLUMN IF NOT EXISTS tankers_mobilized INT DEFAULT 0;`,
		`ALTER TABLE raid_forces ADD COLUMN IF NOT EXISTS cargo_mk1_mobilized INT DEFAULT 0;`,
		`ALTER TABLE raid_forces ADD COLUMN IF NOT EXISTS cargo_mk2_mobilized INT DEFAULT 0;`,
		`ALTER TABLE raid_forces ADD COLUMN IF NOT EXISTS cargo_mk3_mobilized INT DEFAULT 0;`,

		`CREATE TABLE IF NOT EXISTS tax_law (
			id INT PRIMARY KEY DEFAULT 1,
			tax_rate_percent INT DEFAULT 5,
			last_collected_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
			CONSTRAINT single_row CHECK (id = 1)
		);`,
		`INSERT INTO tax_law (id, tax_rate_percent) VALUES (1, 5) ON CONFLICT (id) DO NOTHING;`,

		`CREATE TABLE IF NOT EXISTS world_bosses (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			name VARCHAR(255) UNIQUE NOT NULL,
			emoji VARCHAR(10) DEFAULT '👹',
			max_hp DOUBLE PRECISION NOT NULL,
			current_hp DOUBLE PRECISION NOT NULL,
			loot_pool_dollars DOUBLE PRECISION DEFAULT 0,
			last_defeated_at TIMESTAMP WITH TIME ZONE
		);`,
		`CREATE TABLE IF NOT EXISTS world_boss_contributions (
			boss_id UUID NOT NULL REFERENCES world_bosses(id) ON DELETE CASCADE,
			user_id BIGINT NOT NULL REFERENCES users(telegram_id) ON DELETE CASCADE,
			encampment_id UUID NOT NULL REFERENCES encampments(id) ON DELETE CASCADE,
			damage_dealt DOUBLE PRECISION DEFAULT 0,
			PRIMARY KEY (boss_id, user_id)
		);`,
		`INSERT INTO world_bosses (name, emoji, max_hp, current_hp, loot_pool_dollars) VALUES
			('The Rustlord', '🤖👹', 500000, 500000, 5000),
			('Scrap Titan', '⚙️👹', 1200000, 1200000, 12000),
			('Apex Wraith', '☠️👹', 3000000, 3000000, 30000)
			ON CONFLICT (name) DO NOTHING;`,

		`ALTER TABLE world_bosses ADD COLUMN IF NOT EXISTS retaliation_rating DOUBLE PRECISION DEFAULT 8.0;`,

		`ALTER TABLE world_bosses ADD COLUMN IF NOT EXISTS tier INT NOT NULL DEFAULT 1;`,
		`ALTER TABLE world_bosses ADD COLUMN IF NOT EXISTS total_kills INT NOT NULL DEFAULT 0;`,
		`ALTER TABLE world_bosses ADD COLUMN IF NOT EXISTS is_gauntlet BOOLEAN NOT NULL DEFAULT FALSE;`,
		`ALTER TABLE world_bosses ADD COLUMN IF NOT EXISTS enrage_threshold_pct DOUBLE PRECISION NOT NULL DEFAULT 0;`,
		`UPDATE world_bosses SET tier = 1 WHERE name = 'The Rustlord';`,
		`UPDATE world_bosses SET tier = 2 WHERE name = 'Scrap Titan';`,
		`UPDATE world_bosses SET tier = 3 WHERE name = 'Apex Wraith';`,
		`INSERT INTO world_bosses (name, emoji, max_hp, current_hp, loot_pool_dollars, retaliation_rating, tier, is_gauntlet, enrage_threshold_pct) VALUES
			('The Ravager', '🔥👹', 1800000, 1800000, 18000, 12.0, 2, TRUE, 50.0)
			ON CONFLICT (name) DO NOTHING;`,
		`UPDATE world_bosses SET retaliation_rating = 6.0 WHERE name = 'The Rustlord' AND retaliation_rating = 8.0;`,
		`UPDATE world_bosses SET retaliation_rating = 12.0 WHERE name = 'Scrap Titan' AND retaliation_rating = 8.0;`,
		`UPDATE world_bosses SET retaliation_rating = 22.0 WHERE name = 'Apex Wraith' AND retaliation_rating = 8.0;`,

		`CREATE TABLE IF NOT EXISTS world_boss_attacks (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			boss_id UUID NOT NULL REFERENCES world_bosses(id) ON DELETE CASCADE,
			user_id BIGINT NOT NULL REFERENCES users(telegram_id) ON DELETE CASCADE,
			encampment_id UUID NOT NULL REFERENCES encampments(id) ON DELETE CASCADE,
			soldiers_committed INT DEFAULT 0,
			mechs_committed INT DEFAULT 0,
			state VARCHAR(50) DEFAULT 'marching',
			resolve_time TIMESTAMP WITH TIME ZONE NOT NULL,
			march_minutes DOUBLE PRECISION DEFAULT 8.0,
			damage_dealt DOUBLE PRECISION DEFAULT 0,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		);`,

		`CREATE TABLE IF NOT EXISTS rebellion_support (
			encampment_id UUID PRIMARY KEY REFERENCES encampments(id) ON DELETE CASCADE,
			total_contributed DOUBLE PRECISION DEFAULT 0
		);`,

		`CREATE TABLE IF NOT EXISTS raid_coop_members (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			raid_id UUID NOT NULL REFERENCES raids(id) ON DELETE CASCADE,
			encampment_id UUID NOT NULL REFERENCES encampments(id) ON DELETE CASCADE,
			soldiers_contributed INT DEFAULT 0,
			mechs_contributed INT DEFAULT 0,
			CONSTRAINT unique_raid_coop_member UNIQUE (raid_id, encampment_id)
		);`,

		`ALTER TABLE raid_coop_members ADD COLUMN IF NOT EXISTS state VARCHAR(50) DEFAULT 'marching_to_ally';`,
		`ALTER TABLE raid_coop_members ADD COLUMN IF NOT EXISTS arrival_time TIMESTAMP WITH TIME ZONE;`,

		`CREATE TABLE IF NOT EXISTS agent_tasks (
			user_id BIGINT PRIMARY KEY REFERENCES users(telegram_id) ON DELETE CASCADE,
			mode VARCHAR(50) DEFAULT 'collector',
			is_active BOOLEAN DEFAULT FALSE
		);`,

		`CREATE TABLE IF NOT EXISTS mutation_states (
			encampment_id UUID PRIMARY KEY REFERENCES encampments(id) ON DELETE CASCADE,
			synaptic_lvl INT DEFAULT 1,
			salvage_lvl INT DEFAULT 1,
			bio_lvl INT DEFAULT 1
		);`,

		`CREATE TABLE IF NOT EXISTS research_states (
			encampment_id UUID PRIMARY KEY REFERENCES encampments(id) ON DELETE CASCADE,
			econ_tech_lvl INT DEFAULT 1,
			defense_tech_lvl INT DEFAULT 1,
			military_tech_lvl INT DEFAULT 1
		);`,

		`ALTER TABLE research_states ADD COLUMN IF NOT EXISTS production_tech_lvl INT DEFAULT 1;`,
		`ALTER TABLE research_states ADD COLUMN IF NOT EXISTS integrity_tech_lvl INT DEFAULT 1;`,
		`ALTER TABLE research_states ADD COLUMN IF NOT EXISTS intel_tech_lvl INT DEFAULT 1;`,
		`ALTER TABLE research_states ADD COLUMN IF NOT EXISTS speed_tech_lvl INT DEFAULT 1;`,

		`CREATE TABLE IF NOT EXISTS bank_accounts (
			encampment_id UUID PRIMARY KEY REFERENCES encampments(id) ON DELETE CASCADE,
			balance DOUBLE PRECISION DEFAULT 0.00,
			balance_cash DOUBLE PRECISION DEFAULT 0.00,
			loan_amount DOUBLE PRECISION DEFAULT 0.00,
			loan_cash DOUBLE PRECISION DEFAULT 0.00
		);`,

		`ALTER TABLE bank_accounts ADD COLUMN IF NOT EXISTS balance_cash DOUBLE PRECISION DEFAULT 0.00;`,
		`ALTER TABLE bank_accounts ADD COLUMN IF NOT EXISTS loan_cash DOUBLE PRECISION DEFAULT 0.00;`,

		`CREATE TABLE IF NOT EXISTS clans (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			name VARCHAR(255) UNIQUE NOT NULL,
			leader_id BIGINT NOT NULL REFERENCES users(telegram_id) ON DELETE CASCADE
		);`,
		`ALTER TABLE clans ADD COLUMN IF NOT EXISTS icon VARCHAR(10) DEFAULT '🏴';`,
		`ALTER TABLE clans ADD COLUMN IF NOT EXISTS description TEXT DEFAULT '';`,
		`ALTER TABLE clans ADD COLUMN IF NOT EXISTS recruiting BOOLEAN DEFAULT TRUE;`,

		`CREATE TABLE IF NOT EXISTS federations (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			name VARCHAR(255) UNIQUE NOT NULL,
			icon VARCHAR(10) DEFAULT '🌐',
			description TEXT DEFAULT '',
			founder_clan_id UUID REFERENCES clans(id) ON DELETE SET NULL,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		);`,
		`ALTER TABLE clans ADD COLUMN IF NOT EXISTS federation_id UUID REFERENCES federations(id) ON DELETE SET NULL;`,

		`CREATE TABLE IF NOT EXISTS user_clans (
			user_id BIGINT PRIMARY KEY REFERENCES users(telegram_id) ON DELETE CASCADE,
			clan_id UUID NOT NULL REFERENCES clans(id) ON DELETE CASCADE,
			role VARCHAR(50) NOT NULL
		);`,

		`CREATE TABLE IF NOT EXISTS clan_applications (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			clan_id UUID NOT NULL REFERENCES clans(id) ON DELETE CASCADE,
			user_id BIGINT NOT NULL REFERENCES users(telegram_id) ON DELETE CASCADE,
			status VARCHAR(50) DEFAULT 'pending',
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(clan_id, user_id)
		);`,

		`CREATE TABLE IF NOT EXISTS clan_wars (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			clan_a_id UUID NOT NULL REFERENCES clans(id) ON DELETE CASCADE,
			clan_b_id UUID NOT NULL REFERENCES clans(id) ON DELETE CASCADE,
			score_a DOUBLE PRECISION DEFAULT 0,
			score_b DOUBLE PRECISION DEFAULT 0,
			status VARCHAR(50) DEFAULT 'active',
			started_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
			ends_at TIMESTAMP WITH TIME ZONE NOT NULL
		);`,

		`CREATE TABLE IF NOT EXISTS market_exchange (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			seller_id UUID NOT NULL REFERENCES encampments(id) ON DELETE CASCADE,
			item_type VARCHAR(50) NOT NULL,
			quantity INT NOT NULL,
			price_dollars DOUBLE PRECISION NOT NULL,
			is_sold BOOLEAN DEFAULT FALSE
		);`,

		`ALTER TABLE market_exchange ADD COLUMN IF NOT EXISTS ask_type VARCHAR(50) NOT NULL DEFAULT 'dollars';`,
		`ALTER TABLE market_exchange ADD COLUMN IF NOT EXISTS ask_quantity DOUBLE PRECISION NOT NULL DEFAULT 0;`,
		`UPDATE market_exchange SET ask_quantity = price_dollars WHERE ask_type = 'dollars' AND ask_quantity = 0 AND price_dollars > 0;`,

		`CREATE TABLE IF NOT EXISTS spy_missions (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			spy_id UUID NOT NULL REFERENCES encampments(id) ON DELETE CASCADE,
			target_id UUID NOT NULL REFERENCES encampments(id) ON DELETE CASCADE,
			is_intercepted BOOLEAN DEFAULT FALSE,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		);`,

		`ALTER TABLE spy_missions ADD COLUMN IF NOT EXISTS resolved BOOLEAN DEFAULT FALSE;`,
		`ALTER TABLE spy_missions ADD COLUMN IF NOT EXISTS resolve_time TIMESTAMP WITH TIME ZONE;`,

		`CREATE TABLE IF NOT EXISTS arena_queue (
			user_id BIGINT PRIMARY KEY REFERENCES users(telegram_id) ON DELETE CASCADE,
			bracket VARCHAR(50) NOT NULL,
			entered_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		);`,

		`ALTER TABLE arena_queue ADD COLUMN IF NOT EXISTS entered_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP;`,

		`CREATE TABLE IF NOT EXISTS arena_battles (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			bracket VARCHAR(50) NOT NULL,
			winner_username VARCHAR(255) NOT NULL,
			loser_username VARCHAR(255) NOT NULL,
			winner_loot DOUBLE PRECISION DEFAULT 0.00,
			battle_time TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		);`,

		`CREATE TABLE IF NOT EXISTS heroes (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			encampment_id UUID UNIQUE NOT NULL REFERENCES encampments(id) ON DELETE CASCADE,
			name VARCHAR(255) NOT NULL,
			trait VARCHAR(255) NOT NULL,
			injuries VARCHAR(255) NOT NULL,
			battles_survived INT DEFAULT 0,
			superpower VARCHAR(255) NOT NULL,
			level INT DEFAULT 1,
			xp INT DEFAULT 0
		);`,

		`ALTER TABLE heroes ADD COLUMN IF NOT EXISTS level INT DEFAULT 1;`,
		`ALTER TABLE heroes ADD COLUMN IF NOT EXISTS xp INT DEFAULT 0;`,

		`ALTER TABLE heroes ADD COLUMN IF NOT EXISTS skill_points INT NOT NULL DEFAULT 0;`,
		`ALTER TABLE heroes ADD COLUMN IF NOT EXISTS story_arc_stage INT NOT NULL DEFAULT 0;`,
		`CREATE TABLE IF NOT EXISTS hero_skills_unlocked (
			hero_id UUID NOT NULL REFERENCES heroes(id) ON DELETE CASCADE,
			skill_key VARCHAR(64) NOT NULL,
			unlocked_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY (hero_id, skill_key)
		);`,
		`ALTER TABLE player_gear ADD COLUMN IF NOT EXISTS equipped_by_hero BOOLEAN NOT NULL DEFAULT FALSE;`,

		`CREATE TABLE IF NOT EXISTS notifications (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id BIGINT NOT NULL REFERENCES users(telegram_id) ON DELETE CASCADE,
			message TEXT NOT NULL,
			is_sent BOOLEAN DEFAULT FALSE,
			queued_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		);`,
		`ALTER TABLE notifications ADD COLUMN IF NOT EXISTS failed_attempts INT NOT NULL DEFAULT 0;`,

		`CREATE TABLE IF NOT EXISTS world_state (
			id INT PRIMARY KEY,
			active_weather VARCHAR(50) DEFAULT 'nominal',
			last_changed_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		);`,

		`INSERT INTO world_state (id, active_weather, last_changed_at)
		VALUES (1, 'nominal', CURRENT_TIMESTAMP)
		ON CONFLICT (id) DO NOTHING;`,

		`CREATE TABLE IF NOT EXISTS world_news (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			headline TEXT NOT NULL,
			logged_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		);`,

		`CREATE TABLE IF NOT EXISTS world_events (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			event_type VARCHAR(50) NOT NULL,
			expires_at TIMESTAMP WITH TIME ZONE NOT NULL
		);`,

		`CREATE INDEX IF NOT EXISTS idx_world_events_expires ON world_events(expires_at);`,

		`ALTER TABLE world_events ADD COLUMN IF NOT EXISTS continent VARCHAR(50) NOT NULL DEFAULT 'Global';`,
		`CREATE INDEX IF NOT EXISTS idx_world_events_continent ON world_events(continent, expires_at);`,

		`ALTER TABLE world_events ADD COLUMN IF NOT EXISTS title VARCHAR(150) NOT NULL DEFAULT 'World Event';`,
		`ALTER TABLE world_events ALTER COLUMN title TYPE VARCHAR(500);`,
		`ALTER TABLE world_events ADD COLUMN IF NOT EXISTS starts_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP;`,

		`ALTER TABLE world_events ALTER COLUMN title TYPE VARCHAR(300);`,

		`CREATE TABLE IF NOT EXISTS exploration_sites (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			continent VARCHAR(50) NOT NULL,
			site_name VARCHAR(255) NOT NULL,
			site_type VARCHAR(50) NOT NULL,
			reward_type VARCHAR(50) NOT NULL,
			reward_amount DOUBLE PRECISION NOT NULL,
			expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
			claimed_by UUID REFERENCES encampments(id) ON DELETE SET NULL,
			claimed_at TIMESTAMP WITH TIME ZONE
		);`,
		`CREATE INDEX IF NOT EXISTS idx_exploration_sites_continent ON exploration_sites(continent, claimed_by, expires_at);`,

		`CREATE TABLE IF NOT EXISTS exploration_dispatches (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			site_id UUID NOT NULL UNIQUE REFERENCES exploration_sites(id) ON DELETE CASCADE,
			encampment_id UUID NOT NULL REFERENCES encampments(id) ON DELETE CASCADE,
			user_id BIGINT NOT NULL REFERENCES users(telegram_id) ON DELETE CASCADE,
			resolve_time TIMESTAMP WITH TIME ZONE NOT NULL
		);`,

		`CREATE TABLE IF NOT EXISTS encampment_discoveries (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			observer_encampment_id UUID NOT NULL REFERENCES encampments(id) ON DELETE CASCADE,
			target_encampment_id UUID REFERENCES encampments(id) ON DELETE CASCADE,
			target_key VARCHAR(100),
			discovery_method VARCHAR(50) NOT NULL,
			discovered_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
			last_seen_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
			CONSTRAINT encampment_discoveries_one_target CHECK (
				(target_encampment_id IS NOT NULL AND target_key IS NULL)
				OR (target_encampment_id IS NULL AND target_key IS NOT NULL)
			)
		);`,
		`CREATE UNIQUE INDEX IF NOT EXISTS uq_encampment_discoveries_encampment_target
			ON encampment_discoveries(observer_encampment_id, target_encampment_id)
			WHERE target_encampment_id IS NOT NULL;`,
		`CREATE UNIQUE INDEX IF NOT EXISTS uq_encampment_discoveries_system_target
			ON encampment_discoveries(observer_encampment_id, target_key)
			WHERE target_key IS NOT NULL;`,
		`CREATE INDEX IF NOT EXISTS idx_encampment_discoveries_observer_recent
			ON encampment_discoveries(observer_encampment_id, last_seen_at DESC);`,

		`ALTER TABLE raids ADD COLUMN IF NOT EXISTS origin_x INT;`,
		`ALTER TABLE raids ADD COLUMN IF NOT EXISTS origin_y INT;`,
		`ALTER TABLE raids ADD COLUMN IF NOT EXISTS destination_x INT;`,
		`ALTER TABLE raids ADD COLUMN IF NOT EXISTS destination_y INT;`,
		`ALTER TABLE raids ADD COLUMN IF NOT EXISTS origin_region VARCHAR(50);`,
		`ALTER TABLE raids ADD COLUMN IF NOT EXISTS destination_region VARCHAR(50);`,
		`ALTER TABLE raids ADD COLUMN IF NOT EXISTS radar_alert_sent_at TIMESTAMP WITH TIME ZONE;`,
		`ALTER TABLE raids ADD COLUMN IF NOT EXISTS movement_state VARCHAR(30) NOT NULL DEFAULT 'moving';`,
		`ALTER TABLE raids ADD COLUMN IF NOT EXISTS pause_reason TEXT;`,
		`ALTER TABLE raids ADD COLUMN IF NOT EXISTS next_route_event_at TIMESTAMP WITH TIME ZONE;`,
		`ALTER TABLE raids ADD COLUMN IF NOT EXISTS route_progress DOUBLE PRECISION;`,
		`ALTER TABLE raids ADD COLUMN IF NOT EXISTS route_progress_at TIMESTAMP WITH TIME ZONE;`,
		`ALTER TABLE raids ADD COLUMN IF NOT EXISTS route_leg_minutes DOUBLE PRECISION;`,
		`UPDATE raids SET route_progress = CASE WHEN state = 'returning' THEN 1.0 ELSE 0.0 END WHERE route_progress IS NULL;`,
		`ALTER TABLE raids ALTER COLUMN route_progress SET DEFAULT 0.0;`,
		`ALTER TABLE raids ALTER COLUMN route_progress SET NOT NULL;`,
		`DO $$
		BEGIN
			IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'raids_route_progress_range') THEN
				ALTER TABLE raids ADD CONSTRAINT raids_route_progress_range
					CHECK (route_progress >= 0.0 AND route_progress <= 1.0);
			END IF;
		END $$;`,

		`ALTER TABLE raids DROP CONSTRAINT IF EXISTS raids_movement_state_valid;`,
		`DO $$
		BEGIN
			IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'raids_movement_state_valid_v2') THEN
				ALTER TABLE raids ADD CONSTRAINT raids_movement_state_valid_v2
					CHECK (movement_state IN ('moving', 'encounter_pending', 'encounter_battle', 'battle_recovery', 'weather_paused', 'supply_paused', 'awaiting_reinforcement', 'camped')) NOT VALID;
			END IF;
		END $$;`,
		`CREATE INDEX IF NOT EXISTS idx_raids_marching_radar_pending
			ON raids(resolve_time)
			WHERE state = 'marching' AND defender_id IS NOT NULL AND radar_alert_sent_at IS NULL;`,
		`CREATE INDEX IF NOT EXISTS idx_raids_active_movement
			ON raids(state, movement_state, resolve_time)
			WHERE state IN ('marching', 'returning');`,

		`CREATE TABLE IF NOT EXISTS clan_diplomacy (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			clan_a_id UUID NOT NULL REFERENCES clans(id) ON DELETE CASCADE,
			clan_b_id UUID NOT NULL REFERENCES clans(id) ON DELETE CASCADE,
			pact_type VARCHAR(50) NOT NULL,
			status VARCHAR(50) DEFAULT 'pending',
			proposed_by BIGINT NOT NULL REFERENCES users(telegram_id) ON DELETE CASCADE,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
			responded_at TIMESTAMP WITH TIME ZONE
		);`,
		`CREATE INDEX IF NOT EXISTS idx_clan_diplomacy_clans ON clan_diplomacy(clan_a_id, clan_b_id, status);`,

		`CREATE TABLE IF NOT EXISTS campaign_drafts (
			user_id BIGINT PRIMARY KEY REFERENCES users(telegram_id) ON DELETE CASCADE,
			target_id VARCHAR(50) NOT NULL,
			soldiers INT DEFAULT 0,
			mechs INT DEFAULT 0,
			buggies INT DEFAULT 0,
			ships INT DEFAULT 0,
			jets INT DEFAULT 0,
			nukes INT DEFAULT 0
		);`,

		`ALTER TABLE campaign_drafts ADD COLUMN IF NOT EXISTS destroyers INT DEFAULT 0;`,
		`ALTER TABLE campaign_drafts ADD COLUMN IF NOT EXISTS bombers INT DEFAULT 0;`,
		`ALTER TABLE campaign_drafts ADD COLUMN IF NOT EXISTS battlecruisers INT DEFAULT 0;`,
		`ALTER TABLE campaign_drafts ADD COLUMN IF NOT EXISTS deathstars INT DEFAULT 0;`,
		`ALTER TABLE campaign_drafts ADD COLUMN IF NOT EXISTS haulers INT DEFAULT 0;`,
		`ALTER TABLE campaign_drafts ADD COLUMN IF NOT EXISTS tankers INT DEFAULT 0;`,
		`ALTER TABLE campaign_drafts ADD COLUMN IF NOT EXISTS cargo_mk1 INT DEFAULT 0;`,
		`ALTER TABLE campaign_drafts ADD COLUMN IF NOT EXISTS cargo_mk2 INT DEFAULT 0;`,
		`ALTER TABLE campaign_drafts ADD COLUMN IF NOT EXISTS cargo_mk3 INT DEFAULT 0;`,

		`CREATE OR REPLACE FUNCTION notify_realtime_event() 
		RETURNS trigger AS $$
		BEGIN
			PERFORM pg_notify('realtime_notification_event', NEW.id::text);
			RETURN NEW;
		END;
		$$ LANGUAGE plpgsql;`,

		`DROP TRIGGER IF EXISTS trg_after_notification_insert ON notifications;`,
		`CREATE TRIGGER trg_after_notification_insert
		AFTER INSERT ON notifications
		FOR EACH ROW
		EXECUTE FUNCTION notify_realtime_event();`,

		`CREATE TABLE IF NOT EXISTS ai_feature_flags (
			feature     VARCHAR(50) PRIMARY KEY,
			enabled     BOOLEAN NOT NULL DEFAULT TRUE,
			updated_at  TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		);`,

		`CREATE TABLE IF NOT EXISTS ai_permissions (
			user_id     BIGINT NOT NULL REFERENCES users(telegram_id) ON DELETE CASCADE,
			feature     VARCHAR(50) NOT NULL,
			enabled     BOOLEAN NOT NULL DEFAULT TRUE,
			updated_at  TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY (user_id, feature)
		);`,

		`CREATE TABLE IF NOT EXISTS ai_memory (
			id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id      BIGINT NOT NULL REFERENCES users(telegram_id) ON DELETE CASCADE,
			scope        VARCHAR(100) NOT NULL,
			role         VARCHAR(20) NOT NULL,
			content      TEXT NOT NULL,
			tool_call_id VARCHAR(100),
			created_at   TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		);`,

		`CREATE INDEX IF NOT EXISTS idx_ai_memory_user_scope_time ON ai_memory (user_id, scope, created_at);`,

		`CREATE TABLE IF NOT EXISTS ai_cost_log (
			id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id        BIGINT REFERENCES users(telegram_id) ON DELETE SET NULL,
			feature        VARCHAR(50) NOT NULL,
			provider       VARCHAR(50) NOT NULL,
			model          VARCHAR(100) NOT NULL,
			input_tokens   INT NOT NULL DEFAULT 0,
			output_tokens  INT NOT NULL DEFAULT 0,
			cost_usd       DOUBLE PRECISION NOT NULL DEFAULT 0,
			created_at     TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		);`,

		`CREATE INDEX IF NOT EXISTS idx_ai_cost_log_user_time ON ai_cost_log (user_id, created_at);`,
		`CREATE INDEX IF NOT EXISTS idx_ai_cost_log_time ON ai_cost_log (created_at);`,

		`INSERT INTO ai_feature_flags (feature, enabled) VALUES
			('ai_planet_governor', TRUE),
			('ai_fleet_commander', TRUE),
			('ai_economy_advisor', TRUE),
			('ai_research_planner', TRUE),
			('ai_battle_analyst', TRUE),
			('ai_guild_assistant', TRUE),
			('ai_dynamic_galaxy', TRUE),
			('ai_npc_intelligence', TRUE),
			('ai_developer_console', TRUE)
		ON CONFLICT (feature) DO NOTHING;`,

		`CREATE TABLE IF NOT EXISTS governor_settings (
			encampment_id      UUID PRIMARY KEY REFERENCES encampments(id) ON DELETE CASCADE,
			autopilot_enabled  BOOLEAN NOT NULL DEFAULT FALSE,
			updated_at         TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		);`,

		`ALTER TABLE workshop_inventory ADD COLUMN IF NOT EXISTS liberators INT DEFAULT 0;`,
		`ALTER TABLE workshop_inventory ADD COLUMN IF NOT EXISTS observers INT DEFAULT 0;`,
		`ALTER TABLE workshop_inventory ADD COLUMN IF NOT EXISTS wraiths INT DEFAULT 0;`,
		`ALTER TABLE workshop_inventory ADD COLUMN IF NOT EXISTS piercing_missiles INT DEFAULT 0;`,
		`ALTER TABLE workshop_inventory ADD COLUMN IF NOT EXISTS guardians INT DEFAULT 0;`,
		`ALTER TABLE workshop_inventory ADD COLUMN IF NOT EXISTS cargo_mk1 INT DEFAULT 0;`,
		`ALTER TABLE workshop_inventory ADD COLUMN IF NOT EXISTS cargo_mk2 INT DEFAULT 0;`,
		`ALTER TABLE workshop_inventory ADD COLUMN IF NOT EXISTS cargo_mk3 INT DEFAULT 0;`,

		`ALTER TABLE campaign_drafts ADD COLUMN IF NOT EXISTS liberators INT DEFAULT 0;`,
		`ALTER TABLE campaign_drafts ADD COLUMN IF NOT EXISTS wraiths INT DEFAULT 0;`,

		`ALTER TABLE raid_forces ADD COLUMN IF NOT EXISTS liberators_mobilized INT DEFAULT 0;`,
		`ALTER TABLE raid_forces ADD COLUMN IF NOT EXISTS wraiths_mobilized INT DEFAULT 0;`,

		`ALTER TABLE workshop_inventory ADD COLUMN IF NOT EXISTS garrisoned_soldiers INT DEFAULT 0;`,
		`ALTER TABLE workshop_inventory ADD COLUMN IF NOT EXISTS garrisoned_mechs INT DEFAULT 0;`,

		`ALTER TABLE campaign_drafts ADD COLUMN IF NOT EXISTS step_size INT DEFAULT 1;`,

		`ALTER TABLE raids ADD COLUMN IF NOT EXISTS leg_started_at TIMESTAMP WITH TIME ZONE;`,
		`ALTER TABLE raids ADD COLUMN IF NOT EXISTS leg_total_minutes DOUBLE PRECISION;`,
		`ALTER TABLE raids ADD COLUMN IF NOT EXISTS movement_state VARCHAR(30) NOT NULL DEFAULT 'moving';`,
		`ALTER TABLE raids ADD COLUMN IF NOT EXISTS paused_remaining_minutes DOUBLE PRECISION;`,
		`ALTER TABLE raids ADD COLUMN IF NOT EXISTS active_encounter_id UUID;`,
		`ALTER TABLE raids ADD COLUMN IF NOT EXISTS paused_at TIMESTAMP WITH TIME ZONE;`,
		`UPDATE raids SET leg_started_at = COALESCE(leg_started_at, created_at, CURRENT_TIMESTAMP) WHERE leg_started_at IS NULL;`,
		`UPDATE raids SET leg_total_minutes = COALESCE(leg_total_minutes, base_march_minutes, 15.0) WHERE leg_total_minutes IS NULL;`,
		`CREATE TABLE IF NOT EXISTS road_encounters (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			raid_a_id UUID NOT NULL REFERENCES raids(id) ON DELETE CASCADE,
			raid_b_id UUID NOT NULL REFERENCES raids(id) ON DELETE CASCADE,
			location_x INT NOT NULL,
			location_y INT NOT NULL,
			status VARCHAR(20) NOT NULL DEFAULT 'pending',
			decision_a VARCHAR(20),
			decision_b VARCHAR(20),
			outcome VARCHAR(20),
			winner_raid_id UUID REFERENCES raids(id) ON DELETE SET NULL,
			created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
			response_deadline TIMESTAMP WITH TIME ZONE NOT NULL,
			resolved_at TIMESTAMP WITH TIME ZONE,
			CONSTRAINT road_encounters_distinct_parties CHECK (raid_a_id <> raid_b_id),
			CONSTRAINT road_encounters_ordered_pair CHECK (raid_a_id::text < raid_b_id::text)
		);`,
		`CREATE UNIQUE INDEX IF NOT EXISTS uq_road_encounters_pending_pair ON road_encounters(raid_a_id, raid_b_id) WHERE status = 'pending';`,
		`CREATE INDEX IF NOT EXISTS idx_road_encounters_pending_deadline ON road_encounters(response_deadline) WHERE status = 'pending';`,
		`CREATE INDEX IF NOT EXISTS idx_road_encounters_raid_a_recent ON road_encounters(raid_a_id, created_at DESC);`,
		`CREATE INDEX IF NOT EXISTS idx_road_encounters_raid_b_recent ON road_encounters(raid_b_id, created_at DESC);`,
		`DO $$
		BEGIN
			IF NOT EXISTS (
				SELECT 1 FROM pg_constraint WHERE conname = 'raids_active_encounter_id_fkey'
			) THEN
				ALTER TABLE raids
					ADD CONSTRAINT raids_active_encounter_id_fkey
					FOREIGN KEY (active_encounter_id) REFERENCES road_encounters(id) ON DELETE SET NULL;
			END IF;
		END $$;`,
		`CREATE INDEX IF NOT EXISTS idx_raids_moving_route_scan ON raids(state) WHERE state IN ('marching', 'returning') AND movement_state = 'moving';`,

		`CREATE TABLE IF NOT EXISTS road_base_encounters (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			raid_id UUID NOT NULL REFERENCES raids(id) ON DELETE CASCADE,
			encampment_id UUID NOT NULL REFERENCES encampments(id) ON DELETE CASCADE,
			location_x INT NOT NULL,
			location_y INT NOT NULL,
			status VARCHAR(20) NOT NULL DEFAULT 'pending',
			outcome VARCHAR(20),
			created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
			response_deadline TIMESTAMP WITH TIME ZONE NOT NULL,
			resolved_at TIMESTAMP WITH TIME ZONE,
			CONSTRAINT road_base_encounters_status CHECK (status IN ('pending', 'resolved'))
		);`,
		`CREATE UNIQUE INDEX IF NOT EXISTS uq_road_base_encounters_pending_pair ON road_base_encounters(raid_id, encampment_id) WHERE status = 'pending';`,
		`CREATE INDEX IF NOT EXISTS idx_road_base_encounters_pending_deadline ON road_base_encounters(response_deadline) WHERE status = 'pending';`,
		`CREATE INDEX IF NOT EXISTS idx_road_base_encounters_raid_recent ON road_base_encounters(raid_id, created_at DESC);`,
		`ALTER TABLE raids ADD COLUMN IF NOT EXISTS active_base_encounter_id UUID;`,
		`DO $$
		BEGIN
			IF NOT EXISTS (
				SELECT 1 FROM pg_constraint WHERE conname = 'raids_active_base_encounter_id_fkey'
			) THEN
				ALTER TABLE raids
					ADD CONSTRAINT raids_active_base_encounter_id_fkey
					FOREIGN KEY (active_base_encounter_id) REFERENCES road_base_encounters(id) ON DELETE SET NULL;
			END IF;
		END $$;`,

		`CREATE TABLE IF NOT EXISTS route_incidents (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			raid_id UUID NOT NULL REFERENCES raids(id) ON DELETE CASCADE,
			incident_type VARCHAR(20) NOT NULL,
			severity INT NOT NULL DEFAULT 1,
			location_x INT NOT NULL,
			location_y INT NOT NULL,
			created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
			cleared_at TIMESTAMP WITH TIME ZONE NOT NULL,
			resolved BOOLEAN NOT NULL DEFAULT FALSE
		);`,
		`CREATE INDEX IF NOT EXISTS idx_route_incidents_pending_clear ON route_incidents(cleared_at) WHERE resolved = FALSE;`,
		`CREATE UNIQUE INDEX IF NOT EXISTS uq_route_incidents_active_raid ON route_incidents(raid_id) WHERE resolved = FALSE;`,
		`ALTER TABLE raids ADD COLUMN IF NOT EXISTS active_incident_id UUID;`,
		`DO $$
		BEGIN
			IF NOT EXISTS (
				SELECT 1 FROM pg_constraint WHERE conname = 'raids_active_incident_id_fkey'
			) THEN
				ALTER TABLE raids
					ADD CONSTRAINT raids_active_incident_id_fkey
					FOREIGN KEY (active_incident_id) REFERENCES route_incidents(id) ON DELETE SET NULL;
			END IF;
		END $$;`,
		`CREATE TABLE IF NOT EXISTS supply_convoys (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			home_encampment_id UUID NOT NULL REFERENCES encampments(id) ON DELETE CASCADE,
			target_raid_id UUID NOT NULL REFERENCES raids(id) ON DELETE CASCADE,
			state VARCHAR(20) NOT NULL DEFAULT 'marching',
			rations_carried DOUBLE PRECISION NOT NULL DEFAULT 0,
			ammo_carried DOUBLE PRECISION NOT NULL DEFAULT 0,
			electricity_carried DOUBLE PRECISION NOT NULL DEFAULT 0,
			logistics_carried DOUBLE PRECISION NOT NULL DEFAULT 0,
			haulers_committed INT NOT NULL DEFAULT 0,
			tankers_committed INT NOT NULL DEFAULT 0,
			origin_x INT NOT NULL,
			origin_y INT NOT NULL,
			destination_x INT NOT NULL,
			destination_y INT NOT NULL,
			created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
			resolve_time TIMESTAMP WITH TIME ZONE NOT NULL
		);`,
		`CREATE INDEX IF NOT EXISTS idx_supply_convoys_pending ON supply_convoys(resolve_time) WHERE state = 'marching';`,
		`CREATE INDEX IF NOT EXISTS idx_supply_convoys_target ON supply_convoys(target_raid_id) WHERE state = 'marching';`,
		`CREATE UNIQUE INDEX IF NOT EXISTS uq_supply_convoys_active_target ON supply_convoys(target_raid_id) WHERE state = 'marching';`,
		`ALTER TABLE raids ADD COLUMN IF NOT EXISTS high_tech_offline BOOLEAN NOT NULL DEFAULT FALSE;`,
		`ALTER TABLE raids ADD COLUMN IF NOT EXISTS power_outage_ticks INT NOT NULL DEFAULT 0;`,

		`ALTER TABLE encampments ADD COLUMN IF NOT EXISTS is_ai_faction BOOLEAN NOT NULL DEFAULT FALSE;`,
		`ALTER TABLE encampments ADD COLUMN IF NOT EXISTS ai_faction_key VARCHAR(50);`,
		`CREATE UNIQUE INDEX IF NOT EXISTS uq_encampments_ai_faction_key ON encampments(ai_faction_key) WHERE ai_faction_key IS NOT NULL;`,

		`ALTER TABLE notifications ADD COLUMN IF NOT EXISTS category VARCHAR(30) NOT NULL DEFAULT 'general';`,
		`CREATE INDEX IF NOT EXISTS idx_notifications_pending_category ON notifications(category) WHERE is_sent = FALSE;`,
		`CREATE TABLE IF NOT EXISTS notification_preferences (
			user_id BIGINT PRIMARY KEY REFERENCES users(telegram_id) ON DELETE CASCADE,
			mute_route_status BOOLEAN NOT NULL DEFAULT FALSE,
			updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE TABLE IF NOT EXISTS speedup_usage_log (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			encampment_id UUID NOT NULL REFERENCES encampments(id) ON DELETE CASCADE,
			scrap_spent DOUBLE PRECISION NOT NULL,
			dollars_spent DOUBLE PRECISION NOT NULL,
			crystal_spent DOUBLE PRECISION NOT NULL,
			created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE INDEX IF NOT EXISTS idx_speedup_usage_log_created ON speedup_usage_log(created_at);`,

		`ALTER TABLE encampments ADD COLUMN IF NOT EXISTS ai_last_decision_at TIMESTAMP WITH TIME ZONE;`,
		`CREATE TABLE IF NOT EXISTS ai_faction_decisions (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			encampment_id UUID NOT NULL REFERENCES encampments(id) ON DELETE CASCADE,
			decided_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
			intent VARCHAR(20) NOT NULL,
			target_encampment_id UUID REFERENCES encampments(id) ON DELETE SET NULL,
			resulting_raid_id UUID REFERENCES raids(id) ON DELETE SET NULL,
			reason TEXT,
			CONSTRAINT ai_faction_decisions_intent CHECK (intent IN ('scout', 'raid', 'idle'))
		);`,
		`CREATE INDEX IF NOT EXISTS idx_ai_faction_decisions_encampment ON ai_faction_decisions(encampment_id, decided_at DESC);`,

		`CREATE TABLE IF NOT EXISTS known_locations (
			observer_encampment_id UUID NOT NULL REFERENCES encampments(id) ON DELETE CASCADE,
			target_encampment_id UUID NOT NULL REFERENCES encampments(id) ON DELETE CASCADE,
			x INT NOT NULL,
			y INT NOT NULL,
			region VARCHAR(50) NOT NULL,
			locked_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY (observer_encampment_id, target_encampment_id)
		);`,
		`ALTER TABLE encampments ADD COLUMN IF NOT EXISTS last_ghost_protocol_at TIMESTAMP WITH TIME ZONE;`,
		`ALTER TABLE ai_faction_decisions DROP CONSTRAINT IF EXISTS ai_faction_decisions_intent;`,
		`ALTER TABLE ai_faction_decisions ADD CONSTRAINT ai_faction_decisions_intent CHECK (intent IN ('scout', 'raid', 'idle', 'flee'));`,

		`CREATE TABLE IF NOT EXISTS scout_missions (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			encampment_id UUID NOT NULL REFERENCES encampments(id) ON DELETE CASCADE,
			scouts_committed INT NOT NULL,
			phase VARCHAR(20) NOT NULL DEFAULT 'searching',
			started_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
			found_target_encampment_id UUID REFERENCES encampments(id) ON DELETE SET NULL,
			found_at TIMESTAMP WITH TIME ZONE,
			found_x INT,
			found_y INT,
			found_region VARCHAR(50),
			return_eta TIMESTAMP WITH TIME ZONE,
			return_leg_started_at TIMESTAMP WITH TIME ZONE,
			return_leg_total_minutes DOUBLE PRECISION,
			origin_x INT,
			origin_y INT,
			bonus_discovery_encampment_id UUID REFERENCES encampments(id) ON DELETE SET NULL,
			last_status_notified_at TIMESTAMP WITH TIME ZONE,
			resources_returned_summary TEXT,
			completed_at TIMESTAMP WITH TIME ZONE,
			CONSTRAINT scout_missions_phase CHECK (phase IN ('searching', 'returning', 'complete'))
		);`,
		`CREATE INDEX IF NOT EXISTS idx_scout_missions_searching ON scout_missions(encampment_id) WHERE phase = 'searching';`,
		`CREATE INDEX IF NOT EXISTS idx_scout_missions_returning ON scout_missions(return_eta) WHERE phase = 'returning';`,

		`ALTER TABLE world_state ADD COLUMN IF NOT EXISTS last_ai_spawn_at TIMESTAMP WITH TIME ZONE;`,
		`ALTER TABLE world_state ADD COLUMN IF NOT EXISTS ai_factions_spawned_count INT NOT NULL DEFAULT 0;`,

		`CREATE TABLE IF NOT EXISTS changelog_entries (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			category VARCHAR(20) NOT NULL,
			title TEXT NOT NULL,
			body TEXT NOT NULL,
			published_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
			CONSTRAINT changelog_entries_category CHECK (category IN ('feature', 'fix', 'balance'))
		);`,
		`CREATE TABLE IF NOT EXISTS changelog_reads (
			user_id BIGINT NOT NULL REFERENCES users(telegram_id) ON DELETE CASCADE,
			entry_id UUID NOT NULL REFERENCES changelog_entries(id) ON DELETE CASCADE,
			read_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY (user_id, entry_id)
		);`,

		`ALTER TABLE notification_preferences ADD COLUMN IF NOT EXISTS mute_scout_status BOOLEAN NOT NULL DEFAULT FALSE;`,

		`ALTER TABLE notifications ADD COLUMN IF NOT EXISTS effect_id TEXT;`,

		`CREATE TABLE IF NOT EXISTS relic_convoys (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			relic_name VARCHAR(255) NOT NULL,
			coordinate_id UUID NOT NULL REFERENCES coordinates(id),
			reward_dollars DOUBLE PRECISION NOT NULL,
			spawned_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
			expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
			claimed_by UUID REFERENCES encampments(id) ON DELETE SET NULL,
			claimed_at TIMESTAMP WITH TIME ZONE
		);`,
		`CREATE INDEX IF NOT EXISTS idx_relic_convoys_active ON relic_convoys(expires_at) WHERE claimed_by IS NULL;`,
		`CREATE INDEX IF NOT EXISTS idx_relic_convoys_claimed ON relic_convoys(claimed_at DESC) WHERE claimed_by IS NOT NULL;`,

		`ALTER TABLE encampments ADD COLUMN IF NOT EXISTS relic_title VARCHAR(255);`,

		`ALTER TABLE encampments ADD COLUMN IF NOT EXISTS is_defeated BOOLEAN NOT NULL DEFAULT FALSE;`,
		`ALTER TABLE encampments ADD COLUMN IF NOT EXISTS epitaph TEXT;`,
		`ALTER TABLE encampments ADD COLUMN IF NOT EXISTS defeated_at TIMESTAMP WITH TIME ZONE;`,
		`CREATE INDEX IF NOT EXISTS idx_encampments_ai_undefeated ON encampments(is_ai_faction, is_defeated) WHERE is_ai_faction = TRUE;`,

		`CREATE TABLE IF NOT EXISTS merchant_offers (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			item_type VARCHAR(50) NOT NULL,
			quantity INT NOT NULL,
			price_dollars DOUBLE PRECISION NOT NULL,
			spawned_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
			expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
			purchased_by UUID REFERENCES encampments(id) ON DELETE SET NULL,
			purchased_at TIMESTAMP WITH TIME ZONE
		);`,
		`CREATE INDEX IF NOT EXISTS idx_merchant_offers_active ON merchant_offers(expires_at) WHERE purchased_by IS NULL;`,

		`CREATE TABLE IF NOT EXISTS constellations (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			name VARCHAR(255) NOT NULL,
			banner_emoji VARCHAR(10) NOT NULL DEFAULT '✨',
			founder_clan_id UUID NOT NULL REFERENCES clans(id) ON DELETE CASCADE,
			status VARCHAR(20) NOT NULL DEFAULT 'forming',
			created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
			activated_at TIMESTAMP WITH TIME ZONE,
			expires_at TIMESTAMP WITH TIME ZONE,
			last_dividend_at TIMESTAMP WITH TIME ZONE,
			CONSTRAINT constellations_status CHECK (status IN ('forming', 'active', 'dissolved'))
		);`,
		`CREATE TABLE IF NOT EXISTS constellation_members (
			constellation_id UUID NOT NULL REFERENCES constellations(id) ON DELETE CASCADE,
			clan_id UUID NOT NULL REFERENCES clans(id) ON DELETE CASCADE,
			invited_by BIGINT NOT NULL REFERENCES users(telegram_id) ON DELETE CASCADE,
			status VARCHAR(20) NOT NULL DEFAULT 'pending',
			responded_at TIMESTAMP WITH TIME ZONE,
			PRIMARY KEY (constellation_id, clan_id),
			CONSTRAINT constellation_members_status CHECK (status IN ('pending', 'accepted', 'rejected'))
		);`,
		`CREATE INDEX IF NOT EXISTS idx_constellation_members_clan ON constellation_members(clan_id, status);`,
		`CREATE INDEX IF NOT EXISTS idx_constellations_active ON constellations(status, expires_at) WHERE status = 'active';`,

		`CREATE TABLE IF NOT EXISTS player_event_counts (
			user_id BIGINT NOT NULL REFERENCES users(telegram_id) ON DELETE CASCADE,
			trigger VARCHAR(50) NOT NULL,
			count INT NOT NULL DEFAULT 0,
			PRIMARY KEY (user_id, trigger)
		);`,
		`CREATE TABLE IF NOT EXISTS player_achievements (
			user_id BIGINT NOT NULL REFERENCES users(telegram_id) ON DELETE CASCADE,
			achievement_key VARCHAR(64) NOT NULL,
			unlocked_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY (user_id, achievement_key)
		);`,
		`CREATE TABLE IF NOT EXISTS player_quest_progress (
			user_id BIGINT NOT NULL REFERENCES users(telegram_id) ON DELETE CASCADE,
			quest_key VARCHAR(64) NOT NULL,
			period_start DATE NOT NULL,
			progress INT NOT NULL DEFAULT 0,
			completed_at TIMESTAMP WITH TIME ZONE,
			claimed_at TIMESTAMP WITH TIME ZONE,
			PRIMARY KEY (user_id, quest_key, period_start)
		);`,
		`CREATE INDEX IF NOT EXISTS idx_player_quest_progress_lookup ON player_quest_progress(user_id, period_start);`,

		`CREATE TABLE IF NOT EXISTS player_gear (
			encampment_id UUID NOT NULL REFERENCES encampments(id) ON DELETE CASCADE,
			gear_key VARCHAR(64) NOT NULL,
			quantity INT NOT NULL DEFAULT 0,
			equipped BOOLEAN NOT NULL DEFAULT FALSE,
			PRIMARY KEY (encampment_id, gear_key)
		);`,
		`CREATE INDEX IF NOT EXISTS idx_player_gear_equipped ON player_gear(encampment_id) WHERE equipped = TRUE;`,
		`CREATE TABLE IF NOT EXISTS crafting_queue (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			encampment_id UUID NOT NULL REFERENCES encampments(id) ON DELETE CASCADE,
			gear_key VARCHAR(64) NOT NULL,
			started_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
			completes_at TIMESTAMP WITH TIME ZONE NOT NULL,
			is_completed BOOLEAN NOT NULL DEFAULT FALSE
		);`,
		`CREATE INDEX IF NOT EXISTS idx_crafting_queue_pending ON crafting_queue(completes_at) WHERE is_completed = FALSE;`,
		`CREATE INDEX IF NOT EXISTS idx_crafting_queue_camp ON crafting_queue(encampment_id, is_completed);`,
		`CREATE TABLE IF NOT EXISTS game_seasons (
			id SERIAL PRIMARY KEY,
			season_number INT NOT NULL UNIQUE,
			theme_key VARCHAR(64) NOT NULL,
			title VARCHAR(128) NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			modifiers_json JSONB NOT NULL DEFAULT '{}'::jsonb,
			starts_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
			ends_at TIMESTAMP WITH TIME ZONE NOT NULL,
			is_active BOOLEAN NOT NULL DEFAULT TRUE
		);`,
		`CREATE TABLE IF NOT EXISTS season_standings (
			season_id INT NOT NULL REFERENCES game_seasons(id) ON DELETE CASCADE,
			user_id BIGINT NOT NULL REFERENCES users(telegram_id) ON DELETE CASCADE,
			points BIGINT NOT NULL DEFAULT 0,
			raids_won INT NOT NULL DEFAULT 0,
			bosses_damaged INT NOT NULL DEFAULT 0,
			updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY (season_id, user_id)
		);`,
		`CREATE INDEX IF NOT EXISTS idx_season_standings_points ON season_standings(season_id, points DESC);`,
		`CREATE TABLE IF NOT EXISTS sector_anomalies (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			anomaly_key VARCHAR(64) NOT NULL,
			x INT NOT NULL,
			y INT NOT NULL,
			region VARCHAR(32) NOT NULL DEFAULT 'Africa',
			danger INT NOT NULL DEFAULT 1,
			discovered_by BIGINT REFERENCES users(telegram_id) ON DELETE SET NULL,
			expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
			created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE INDEX IF NOT EXISTS idx_sector_anomalies_expires ON sector_anomalies(expires_at);`,
	}
}
