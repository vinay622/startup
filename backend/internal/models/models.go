package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

type JSONB map[string]interface{}

func (j JSONB) Value() (driver.Value, error) {
	return json.Marshal(j)
}

func (j *JSONB) Scan(value interface{}) error {
	b, ok := value.([]byte)
	if !ok {
		return errors.New("type assertion to []byte failed")
	}
	return json.Unmarshal(b, &j)
}

type User struct {
	ID                uuid.UUID  `json:"id" db:"id"`
	Email             string     `json:"email" db:"email"`
	PasswordHash      string     `json:"-" db:"password_hash"`
	Name              string     `json:"name" db:"name"`
	PhotoURL          string     `json:"photo_url" db:"photo_url"`
	Headline          string     `json:"headline" db:"headline"`
	Organization      string     `json:"organization" db:"organization"`
	Role              string     `json:"role" db:"role"`
	Location          string     `json:"location" db:"location"`
	Bio               string     `json:"bio" db:"bio"`
	Languages         []string   `json:"languages" db:"languages"`
	Skills            []string   `json:"skills" db:"skills"`
	Interests         []string   `json:"interests" db:"interests"`
	ContactPrefs      JSONB      `json:"contact_preferences" db:"contact_preferences"`
	Visibility        JSONB      `json:"visibility_settings" db:"visibility_settings"`
	AuthProvider      string     `json:"auth_provider" db:"auth_provider"`
	AuthProviderID    string     `json:"-" db:"auth_provider_id"`
	IsOrganizer       bool       `json:"is_organizer" db:"is_organizer"`
	IsAdmin           bool       `json:"is_admin" db:"is_admin"`
	IsActive          bool       `json:"is_active" db:"is_active"`
	AgeConfirmed      bool       `json:"age_confirmed" db:"age_confirmed"`
	PrivacyAcceptedAt *time.Time `json:"privacy_accepted_at" db:"privacy_accepted_at"`
	CreatedAt         time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at" db:"updated_at"`
}

type Event struct {
	ID                  uuid.UUID              `json:"id" db:"id"`
	OrganizerID         uuid.UUID              `json:"organizer_id" db:"organizer_id"`
	Title               string                 `json:"title" db:"title"`
	Description         string                 `json:"description" db:"description"`
	CoverImageURL       string                 `json:"cover_image_url" db:"cover_image_url"`
	Venue               string                 `json:"venue" db:"venue"`
	EventDate           *time.Time             `json:"event_date" db:"event_date"`
	Capacity            int                    `json:"capacity" db:"capacity"`
	RegistrationDeadline *time.Time            `json:"registration_deadline" db:"registration_deadline"`
	NumRounds           int                    `json:"num_rounds" db:"num_rounds"`
	RoundDuration       int                    `json:"round_duration_minutes" db:"round_duration_minutes"`
	Visibility          string                 `json:"visibility" db:"visibility"`
	JoinCode            string                 `json:"join_code" db:"join_code"`
	Status              string                 `json:"status" db:"status"`
	Moderation          JSONB                  `json:"moderation_settings" db:"moderation_settings"`
	CreatedAt           time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt           time.Time              `json:"updated_at" db:"updated_at"`
}

type EventMembership struct {
	ID         uuid.UUID  `json:"id" db:"id"`
	EventID    uuid.UUID  `json:"event_id" db:"event_id"`
	UserID     uuid.UUID  `json:"user_id" db:"user_id"`
	Status     string     `json:"status" db:"status"`
	JoinedAt   time.Time  `json:"joined_at" db:"joined_at"`
	ApprovedAt *time.Time `json:"approved_at,omitempty" db:"approved_at"`
}

type Give struct {
	ID           uuid.UUID `json:"id" db:"id"`
	UserID       uuid.UUID `json:"user_id" db:"user_id"`
	EventID      uuid.UUID `json:"event_id" db:"event_id"`
	Title        string    `json:"title" db:"title"`
	Description  string    `json:"description" db:"description"`
	CategoryID   *uuid.UUID `json:"category_id" db:"category_id"`
	TimeRequired string    `json:"time_required" db:"time_required"`
	Format       string    `json:"format" db:"format"`
	Tags         []string  `json:"tags" db:"tags"`
	Experience   string    `json:"experience" db:"experience"`
	Availability string    `json:"availability" db:"availability"`
	IsActive     bool      `json:"is_active" db:"is_active"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

type Get struct {
	ID            uuid.UUID  `json:"id" db:"id"`
	UserID        uuid.UUID  `json:"user_id" db:"user_id"`
	EventID       uuid.UUID  `json:"event_id" db:"event_id"`
	Title         string     `json:"title" db:"title"`
	Description   string     `json:"description" db:"description"`
	CategoryID    *uuid.UUID `json:"category_id" db:"category_id"`
	DesiredOutcome string    `json:"desired_outcome" db:"desired_outcome"`
	DiscussionTime string    `json:"discussion_time" db:"discussion_time"`
	Urgency       string     `json:"urgency" db:"urgency"`
	Context       string     `json:"context" db:"context"`
	Tags          []string   `json:"tags" db:"tags"`
	IsActive      bool       `json:"is_active" db:"is_active"`
	CreatedAt     time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at" db:"updated_at"`
}

type MatchingRound struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	EventID     uuid.UUID  `json:"event_id" db:"event_id"`
	RoundNumber int        `json:"round_number" db:"round_number"`
	Status      string     `json:"status" db:"status"`
	StartedAt   *time.Time `json:"started_at" db:"started_at"`
	EndedAt     *time.Time `json:"ended_at" db:"ended_at"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
}

type Match struct {
	ID              uuid.UUID  `json:"id" db:"id"`
	EventID         uuid.UUID  `json:"event_id" db:"event_id"`
	RoundID         *uuid.UUID `json:"round_id" db:"round_id"`
	GiverID         uuid.UUID  `json:"giver_id" db:"giver_id"`
	ReceiverID      uuid.UUID  `json:"receiver_id" db:"receiver_id"`
	GiveID          *uuid.UUID `json:"give_id" db:"give_id"`
	GetID           *uuid.UUID `json:"get_id" db:"get_id"`
	MatchType       string     `json:"match_type" db:"match_type"`
	Score           float64    `json:"score" db:"score"`
	ScoreExplanation string    `json:"score_explanation" db:"score_explanation"`
	Status          string     `json:"status" db:"status"`
	RespondedAt     *time.Time `json:"responded_at" db:"responded_at"`
	CreatedAt       time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at" db:"updated_at"`
}

type Exchange struct {
	ID              uuid.UUID  `json:"id" db:"id"`
	MatchID         uuid.UUID  `json:"match_id" db:"match_id"`
	StartedAt       *time.Time `json:"started_at" db:"started_at"`
	EndedAt         *time.Time `json:"ended_at" db:"ended_at"`
	DurationSeconds int        `json:"duration_seconds" db:"duration_seconds"`
	Status          string     `json:"status" db:"status"`
}

type Feedback struct {
	ID                 uuid.UUID `json:"id" db:"id"`
	ExchangeID         uuid.UUID `json:"exchange_id" db:"exchange_id"`
	FromUserID         uuid.UUID `json:"from_user_id" db:"from_user_id"`
	ConversationHappened bool    `json:"conversation_happened" db:"conversation_happened"`
	Usefulness         int       `json:"usefulness" db:"usefulness"`
	HelpDelivered      bool      `json:"help_delivered" db:"help_delivered"`
	StayConnected      bool      `json:"stay_connected" db:"stay_connected"`
	FollowUpAgreed     bool      `json:"follow_up_agreed" db:"follow_up_agreed"`
	SafetyConcerns     bool      `json:"safety_concerns" db:"safety_concerns"`
	Notes              string    `json:"notes" db:"notes"`
	CreatedAt          time.Time `json:"created_at" db:"created_at"`
}

type Connection struct {
	ID                uuid.UUID  `json:"id" db:"id"`
	UserID            uuid.UUID  `json:"user_id" db:"user_id"`
	ConnectedUserID   uuid.UUID  `json:"connected_user_id" db:"connected_user_id"`
	ExchangeID        *uuid.UUID `json:"exchange_id" db:"exchange_id"`
	ContactShareConsent bool      `json:"contact_share_consent" db:"contact_share_consent"`
	FollowUpCommitment string    `json:"follow_up_commitment" db:"follow_up_commitment"`
	CreatedAt         time.Time  `json:"created_at" db:"created_at"`
}

type Notification struct {
	ID        uuid.UUID              `json:"id" db:"id"`
	UserID    uuid.UUID              `json:"user_id" db:"user_id"`
	Type      string                 `json:"type" db:"type"`
	Title     string                 `json:"title" db:"title"`
	Body      string                 `json:"body" db:"body"`
	Data      JSONB                  `json:"data" db:"data"`
	IsRead    bool                   `json:"is_read" db:"is_read"`
	CreatedAt time.Time              `json:"created_at" db:"created_at"`
}

type Block struct {
	ID        uuid.UUID `json:"id" db:"id"`
	BlockerID uuid.UUID `json:"blocker_id" db:"blocker_id"`
	BlockedID uuid.UUID `json:"blocked_id" db:"blocked_id"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type SafetyReport struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	ReporterID  uuid.UUID  `json:"reporter_id" db:"reporter_id"`
	ReportedID  uuid.UUID  `json:"reported_id" db:"reported_id"`
	EventID     *uuid.UUID `json:"event_id" db:"event_id"`
	Category    string     `json:"category" db:"category"`
	Description string     `json:"description" db:"description"`
	Status      string     `json:"status" db:"status"`
	ResolvedAt  *time.Time `json:"resolved_at" db:"resolved_at"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
}

type OTPCode struct {
	ID        uuid.UUID `json:"id" db:"id"`
	Email     string    `json:"email" db:"email"`
	Code      string    `json:"code" db:"code"`
	ExpiresAt time.Time `json:"expires_at" db:"expires_at"`
	Used      bool      `json:"used" db:"used"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type Category struct {
	ID        uuid.UUID `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Slug      string    `json:"slug" db:"slug"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}
