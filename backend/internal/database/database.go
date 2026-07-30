package database

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func Connect(databaseURL string) error {
	var err error
	DB, err = sql.Open("postgres", databaseURL)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}
	if err = DB.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}
	DB.SetMaxOpenConns(25)
	DB.SetMaxIdleConns(5)
	log.Println("Database connected successfully")
	return nil
}

func Migrate() error {
	schema := `
	CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

	CREATE TABLE IF NOT EXISTS users (
		id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		email VARCHAR(255) UNIQUE,
		password_hash VARCHAR(255),
		name VARCHAR(255) NOT NULL DEFAULT '',
		photo_url TEXT DEFAULT '',
		headline VARCHAR(500) DEFAULT '',
		organization VARCHAR(255) DEFAULT '',
		role VARCHAR(255) DEFAULT '',
		location VARCHAR(255) DEFAULT '',
		bio TEXT DEFAULT '',
		languages TEXT[] DEFAULT '{}',
		skills TEXT[] DEFAULT '{}',
		interests TEXT[] DEFAULT '{}',
		contact_preferences JSONB DEFAULT '{}',
		visibility_settings JSONB DEFAULT '{}',
		auth_provider VARCHAR(50) DEFAULT 'email',
		auth_provider_id VARCHAR(255) DEFAULT '',
		is_organizer BOOLEAN DEFAULT false,
		is_admin BOOLEAN DEFAULT false,
		is_active BOOLEAN DEFAULT true,
		age_confirmed BOOLEAN DEFAULT false,
		privacy_accepted_at TIMESTAMP,
		created_at TIMESTAMP DEFAULT NOW(),
		updated_at TIMESTAMP DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS events (
		id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		organizer_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		title VARCHAR(500) NOT NULL,
		description TEXT DEFAULT '',
		cover_image_url TEXT DEFAULT '',
		venue VARCHAR(500) DEFAULT '',
		event_date TIMESTAMP,
		capacity INT DEFAULT 100,
		registration_deadline TIMESTAMP,
		num_rounds INT DEFAULT 3,
		round_duration_minutes INT DEFAULT 5,
		visibility VARCHAR(50) DEFAULT 'public',
		join_code VARCHAR(20) UNIQUE,
		status VARCHAR(50) DEFAULT 'draft',
		moderation_settings JSONB DEFAULT '{}',
		created_at TIMESTAMP DEFAULT NOW(),
		updated_at TIMESTAMP DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS event_memberships (
		id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		event_id UUID NOT NULL REFERENCES events(id) ON DELETE CASCADE,
		user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		status VARCHAR(50) DEFAULT 'pending',
		joined_at TIMESTAMP DEFAULT NOW(),
		approved_at TIMESTAMP,
		UNIQUE(event_id, user_id)
	);

	CREATE TABLE IF NOT EXISTS categories (
		id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		name VARCHAR(255) NOT NULL UNIQUE,
		slug VARCHAR(255) NOT NULL UNIQUE,
		created_at TIMESTAMP DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS tags (
		id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		name VARCHAR(255) NOT NULL UNIQUE,
		created_at TIMESTAMP DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS gives (
		id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		event_id UUID NOT NULL REFERENCES events(id) ON DELETE CASCADE,
		title VARCHAR(500) NOT NULL,
		description TEXT NOT NULL,
		category_id UUID REFERENCES categories(id),
		time_required VARCHAR(100) DEFAULT '',
		format VARCHAR(100) DEFAULT '',
		tags TEXT[] DEFAULT '{}',
		experience VARCHAR(255) DEFAULT '',
		availability VARCHAR(255) DEFAULT '',
		is_active BOOLEAN DEFAULT true,
		created_at TIMESTAMP DEFAULT NOW(),
		updated_at TIMESTAMP DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS gets (
		id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		event_id UUID NOT NULL REFERENCES events(id) ON DELETE CASCADE,
		title VARCHAR(500) NOT NULL,
		description TEXT NOT NULL,
		category_id UUID REFERENCES categories(id),
		desired_outcome TEXT DEFAULT '',
		discussion_time VARCHAR(100) DEFAULT '',
		urgency VARCHAR(50) DEFAULT '',
		context TEXT DEFAULT '',
		tags TEXT[] DEFAULT '{}',
		is_active BOOLEAN DEFAULT true,
		created_at TIMESTAMP DEFAULT NOW(),
		updated_at TIMESTAMP DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS matching_rounds (
		id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		event_id UUID NOT NULL REFERENCES events(id) ON DELETE CASCADE,
		round_number INT NOT NULL,
		status VARCHAR(50) DEFAULT 'pending',
		started_at TIMESTAMP,
		ended_at TIMESTAMP,
		created_at TIMESTAMP DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS matches (
		id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		event_id UUID NOT NULL REFERENCES events(id) ON DELETE CASCADE,
		round_id UUID REFERENCES matching_rounds(id),
		giver_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		receiver_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		give_id UUID REFERENCES gives(id),
		get_id UUID REFERENCES gets(id),
		match_type VARCHAR(50) DEFAULT 'direct',
		score FLOAT DEFAULT 0,
		score_explanation TEXT DEFAULT '',
		status VARCHAR(50) DEFAULT 'proposed',
		responded_at TIMESTAMP,
		created_at TIMESTAMP DEFAULT NOW(),
		updated_at TIMESTAMP DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS exchanges (
		id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		match_id UUID NOT NULL REFERENCES matches(id) ON DELETE CASCADE,
		started_at TIMESTAMP,
		ended_at TIMESTAMP,
		duration_seconds INT DEFAULT 0,
		status VARCHAR(50) DEFAULT 'pending'
	);

	CREATE TABLE IF NOT EXISTS feedbacks (
		id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		exchange_id UUID NOT NULL REFERENCES exchanges(id) ON DELETE CASCADE,
		from_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		conversation_happened BOOLEAN DEFAULT false,
		usefulness INT DEFAULT 0,
		help_delivered BOOLEAN DEFAULT false,
		stay_connected BOOLEAN DEFAULT false,
		follow_up_agreed BOOLEAN DEFAULT false,
		safety_concerns BOOLEAN DEFAULT false,
		notes TEXT DEFAULT '',
		created_at TIMESTAMP DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS connections (
		id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		connected_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		exchange_id UUID REFERENCES exchanges(id),
		contact_share_consent BOOLEAN DEFAULT false,
		follow_up_commitment TEXT DEFAULT '',
		created_at TIMESTAMP DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS notifications (
		id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		type VARCHAR(100) NOT NULL,
		title VARCHAR(500) NOT NULL,
		body TEXT DEFAULT '',
		data JSONB DEFAULT '{}',
		is_read BOOLEAN DEFAULT false,
		created_at TIMESTAMP DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS blocks (
		id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		blocker_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		blocked_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		created_at TIMESTAMP DEFAULT NOW(),
		UNIQUE(blocker_id, blocked_id)
	);

	CREATE TABLE IF NOT EXISTS safety_reports (
		id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		reporter_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		reported_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		event_id UUID REFERENCES events(id),
		category VARCHAR(100) NOT NULL,
		description TEXT DEFAULT '',
		status VARCHAR(50) DEFAULT 'open',
		resolved_at TIMESTAMP,
		created_at TIMESTAMP DEFAULT NOW(),
		updated_at TIMESTAMP DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS otp_codes (
		id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		email VARCHAR(255) NOT NULL,
		code VARCHAR(6) NOT NULL,
		expires_at TIMESTAMP NOT NULL,
		used BOOLEAN DEFAULT false,
		created_at TIMESTAMP DEFAULT NOW()
	);

	INSERT INTO categories (name, slug) VALUES
		('Product', 'product'),
		('Engineering', 'engineering'),
		('Design', 'design'),
		('Marketing', 'marketing'),
		('Sales', 'sales'),
		('Fundraising', 'fundraising'),
		('Hiring', 'hiring'),
		('Leadership', 'leadership'),
		('Startup', 'startup'),
		('Introductions', 'introductions'),
		('Personal Development', 'personal-development')
	ON CONFLICT (slug) DO NOTHING;
	`
	_, err := DB.Exec(schema)
	if err != nil {
		return fmt.Errorf("migration failed: %w", err)
	}
	log.Println("Database migration completed")
	return nil
}
