package handlers

import (
	"database/sql"
	"net/http"
	"time"

	"giveandget/internal/database"
	"giveandget/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ExchangeHandler struct{}

func (h *ExchangeHandler) StartExchange(c *gin.Context) {
	matchIDStr := c.Param("id")
	userIDStr, _ := c.Get("user_id")

	var match struct {
		ID         string
		EventID    string
		GiverID    string
		ReceiverID string
		Status     string
	}
	err := database.DB.QueryRow(
		`SELECT id, event_id, giver_id, receiver_id, status FROM matches WHERE id=$1 AND (giver_id=$2 OR receiver_id=$2)`,
		matchIDStr, userIDStr,
	).Scan(&match.ID, &match.EventID, &match.GiverID, &match.ReceiverID, &match.Status)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "match not found"})
		return
	}
	if match.Status != "accepted" && match.Status != "active" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "match is not ready for exchange"})
		return
	}

	var eventDuration int
	database.DB.QueryRow(`SELECT round_duration_minutes FROM events WHERE id=$1`, match.EventID).Scan(&eventDuration)

	var exchangeID string
	err = database.DB.QueryRow(
		`SELECT id FROM exchanges WHERE match_id=$1 AND status='waiting'`, matchIDStr,
	).Scan(&exchangeID)

	if err == sql.ErrNoRows {
		exchangeID = uuid.New().String()
		_, err = database.DB.Exec(
			`INSERT INTO exchanges (id, match_id, status) VALUES ($1, $2, 'waiting')`,
			exchangeID, matchIDStr,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create exchange"})
			return
		}
	}

	startTime := time.Now()
	_, err = database.DB.Exec(
		`UPDATE exchanges SET status='active', started_at=$1 WHERE id=$2`,
		startTime, exchangeID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to start exchange"})
		return
	}

	database.DB.Exec(`UPDATE matches SET status='active' WHERE id=$1`, matchIDStr)

	c.JSON(http.StatusOK, gin.H{
		"exchange_id":     exchangeID,
		"started_at":      startTime,
		"duration_minutes": eventDuration,
	})
}

func (h *ExchangeHandler) EndExchange(c *gin.Context) {
	exchangeIDStr := c.Param("id")
	userIDStr, _ := c.Get("user_id")

	var exchange models.Exchange
	err := database.DB.QueryRow(
		`SELECT e.id, e.match_id, e.started_at, e.status FROM exchanges e
		 JOIN matches m ON e.match_id = m.id
		 WHERE e.id=$1 AND (m.giver_id=$2 OR m.receiver_id=$2)`,
		exchangeIDStr, userIDStr,
	).Scan(&exchange.ID, &exchange.MatchID, &exchange.StartedAt, &exchange.Status)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "exchange not found"})
		return
	}
	if exchange.Status != "active" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "exchange is not active"})
		return
	}

	endTime := time.Now()
	duration := 0
	if exchange.StartedAt != nil {
		duration = int(endTime.Sub(*exchange.StartedAt).Seconds())
	}

	_, err = database.DB.Exec(
		`UPDATE exchanges SET status='completed', ended_at=$1, duration_seconds=$2 WHERE id=$3`,
		endTime, duration, exchangeIDStr,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to end exchange"})
		return
	}

	database.DB.Exec(`UPDATE matches SET status='completed' WHERE id=$1`, exchange.MatchID)

	c.JSON(http.StatusOK, gin.H{
		"message":   "exchange completed",
		"duration":  duration,
	})
}

func (h *ExchangeHandler) SubmitFeedback(c *gin.Context) {
	exchangeIDStr := c.Param("id")
	userIDStr, _ := c.Get("user_id")
	userID, _ := uuid.Parse(userIDStr.(string))

	var req models.Feedback
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid feedback"})
		return
	}

	// Check if exchange exists and user is part of it
	var exists bool
	database.DB.QueryRow(
		`SELECT EXISTS(SELECT 1 FROM exchanges e JOIN matches m ON e.match_id = m.id
		 WHERE e.id=$1 AND (m.giver_id=$2 OR m.receiver_id=$2))`,
		exchangeIDStr, userIDStr,
	).Scan(&exists)
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "exchange not found"})
		return
	}

	// Check for duplicate feedback
	database.DB.QueryRow(
		`SELECT EXISTS(SELECT 1 FROM feedbacks WHERE exchange_id=$1 AND from_user_id=$2)`,
		exchangeIDStr, userID,
	).Scan(&exists)
	if exists {
		c.JSON(http.StatusConflict, gin.H{"error": "already submitted feedback"})
		return
	}

	req.ID = uuid.New()
	req.ExchangeID = uuid.MustParse(exchangeIDStr)
	req.FromUserID = userID

	_, err := database.DB.Exec(
		`INSERT INTO feedbacks (id, exchange_id, from_user_id, conversation_happened, usefulness,
		 help_delivered, stay_connected, follow_up_agreed, safety_concerns, notes)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
		req.ID, req.ExchangeID, req.FromUserID, req.ConversationHappened, req.Usefulness,
		req.HelpDelivered, req.StayConnected, req.FollowUpAgreed, req.SafetyConcerns, req.Notes,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to submit feedback"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "feedback submitted"})
}

func (h *ExchangeHandler) ShareContacts(c *gin.Context) {
	exchangeIDStr := c.Param("id")
	userIDStr, _ := c.Get("user_id")
	userID, _ := uuid.Parse(userIDStr.(string))

	var req struct {
		ShareConsent bool   `json:"share_consent"`
		FollowUp     string `json:"follow_up_commitment"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	var matchID, otherUserID string
	err := database.DB.QueryRow(
		`SELECT m.id,
		 CASE WHEN m.giver_id=$2 THEN m.receiver_id::text ELSE m.giver_id::text END
		 FROM exchanges e JOIN matches m ON e.match_id = m.id
		 WHERE e.id=$1 AND (m.giver_id=$2 OR m.receiver_id=$2)`,
		exchangeIDStr, userIDStr,
	).Scan(&matchID, &otherUserID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "exchange not found"})
		return
	}

	// Upsert connection
	_, err = database.DB.Exec(
		`INSERT INTO connections (id, user_id, connected_user_id, exchange_id, contact_share_consent, follow_up_commitment)
		 VALUES ($1,$2,$3,$4,$5,$6)
		 ON CONFLICT (user_id, connected_user_id, exchange_id)
		 DO UPDATE SET contact_share_consent=$5, follow_up_commitment=$6`,
		uuid.New(), userID, otherUserID, exchangeIDStr, req.ShareConsent, req.FollowUp,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to share contacts"})
		return
	}

	// Check if other user also shared
	var mutual bool
	database.DB.QueryRow(
		`SELECT EXISTS(SELECT 1 FROM connections WHERE user_id=$1 AND connected_user_id=$2 AND exchange_id=$3 AND contact_share_consent=true)`,
		otherUserID, userID, exchangeIDStr,
	).Scan(&mutual)

	c.JSON(http.StatusOK, gin.H{
		"message":         "contacts shared",
		"mutual_consent":  mutual,
	})
}

func (h *ExchangeHandler) GetConnections(c *gin.Context) {
	userIDStr, _ := c.Get("user_id")

	rows, err := database.DB.Query(
		`SELECT c.id, c.user_id, c.connected_user_id, c.exchange_id, c.contact_share_consent,
		        c.follow_up_commitment, c.created_at,
		        u.name, u.email, u.photo_url, u.headline
		 FROM connections c JOIN users u ON c.connected_user_id = u.id
		 WHERE c.user_id = $1 AND c.contact_share_consent = true
		 ORDER BY c.created_at DESC`, userIDStr,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch connections"})
		return
	}
	defer rows.Close()

	type ConnectionView struct {
		models.Connection
		ConnectedUser struct {
			Name      string `json:"name"`
			Email     string `json:"email"`
			PhotoURL  string `json:"photo_url"`
			Headline  string `json:"headline"`
		} `json:"connected_user"`
	}

	var connections []ConnectionView
	for rows.Next() {
		var cv ConnectionView
		rows.Scan(&cv.ID, &cv.UserID, &cv.ConnectedUserID, &cv.ExchangeID, &cv.ContactShareConsent,
			&cv.FollowUpCommitment, &cv.CreatedAt,
			&cv.ConnectedUser.Name, &cv.ConnectedUser.Email, &cv.ConnectedUser.PhotoURL, &cv.ConnectedUser.Headline)
		connections = append(connections, cv)
	}
	c.JSON(http.StatusOK, gin.H{"connections": connections})
}
