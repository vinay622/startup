package handlers

import (
	"database/sql"
	"net/http"
	"time"

	"giveandget/internal/database"
	"giveandget/internal/matching"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type MatchingHandler struct {
	Engine *matching.Engine
}

func (h *MatchingHandler) StartRound(c *gin.Context) {
	eventIDStr := c.Param("id")
	userIDStr, _ := c.Get("user_id")

	var event struct {
		OrganizerID uuid.UUID
		Status      string
		NumRounds   int
	}
	err := database.DB.QueryRow(
		`SELECT organizer_id, status, num_rounds FROM events WHERE id = $1`, eventIDStr,
	).Scan(&event.OrganizerID, &event.Status, &event.NumRounds)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "event not found"})
		return
	}
	if event.OrganizerID.String() != userIDStr.(string) {
		c.JSON(http.StatusForbidden, gin.H{"error": "only organizer can start rounds"})
		return
	}
	if event.Status != "live" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "event must be live"})
		return
	}

	// Get current round number
	var currentRound int
	err = database.DB.QueryRow(
		`SELECT COALESCE(MAX(round_number), 0) FROM matching_rounds WHERE event_id = $1 AND status != 'cancelled'`,
		eventIDStr,
	).Scan(&currentRound)

	if currentRound >= event.NumRounds {
		c.JSON(http.StatusBadRequest, gin.H{"error": "all rounds completed"})
		return
	}

	nextRound := currentRound + 1
	roundID := uuid.New()
	now := time.Now()

	_, err = database.DB.Exec(
		`INSERT INTO matching_rounds (id, event_id, round_number, status, started_at)
		 VALUES ($1, $2, $3, 'active', $4)`,
		roundID, eventIDStr, nextRound, now,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create round"})
		return
	}

	// Run matching engine
	matches, err := h.Engine.Run(eventIDStr, roundID.String(), nextRound)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "matching failed: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"round_id": roundID,
		"round":    nextRound,
		"matches":  len(matches),
	})
}

func (h *MatchingHandler) MyMatches(c *gin.Context) {
	eventIDStr := c.Param("id")
	userIDStr, _ := c.Get("user_id")

	rows, err := database.DB.Query(
		`SELECT m.id, m.event_id, m.round_id, m.giver_id, m.receiver_id, m.give_id, m.get_id,
		        m.match_type, m.score, m.score_explanation, m.status, m.created_at,
		        u.name as other_name, u.photo_url as other_photo, u.headline as other_headline,
		        g.title as give_title, gt.title as get_title
		 FROM matches m
		 JOIN users u ON (CASE WHEN m.giver_id = $2 THEN m.receiver_id ELSE m.giver_id END) = u.id
		 LEFT JOIN gives g ON m.give_id = g.id
		 LEFT JOIN gets gt ON m.get_id = gt.id
		 WHERE m.event_id = $1 AND (m.giver_id = $2 OR m.receiver_id = $2)
		 AND m.status IN ('proposed', 'accepted', 'active')
		 ORDER BY m.created_at DESC`, eventIDStr, userIDStr,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch matches"})
		return
	}
	defer rows.Close()

	type MatchView struct {
		ID              string  `json:"id"`
		EventID         string  `json:"event_id"`
		RoundID         *string `json:"round_id"`
		MatchType       string  `json:"match_type"`
		Score           float64 `json:"score"`
		ScoreExplanation string `json:"score_explanation"`
		Status          string  `json:"status"`
		OtherName       string  `json:"other_name"`
		OtherPhoto      string  `json:"other_photo"`
		OtherHeadline   string  `json:"other_headline"`
		GiveTitle       *string `json:"give_title"`
		GetTitle        *string `json:"get_title"`
		CreatedAt       time.Time `json:"created_at"`
	}

	var matches []MatchView
	for rows.Next() {
		var m MatchView
		var roundID sql.NullString
		var giverID, receiverID, giveID, getID string
		var giveTitle, getTitle sql.NullString
		rows.Scan(&m.ID, &m.EventID, &roundID, &giverID, &receiverID, &giveID, &getID,
			&m.MatchType, &m.Score, &m.ScoreExplanation, &m.Status, &m.CreatedAt,
			&m.OtherName, &m.OtherPhoto, &m.OtherHeadline, &giveTitle, &getTitle)
		if roundID.Valid {
			m.RoundID = &roundID.String
		}
		if giveTitle.Valid {
			m.GiveTitle = &giveTitle.String
		}
		if getTitle.Valid {
			m.GetTitle = &getTitle.String
		}
		matches = append(matches, m)
	}

	c.JSON(http.StatusOK, gin.H{"matches": matches})
}

func (h *MatchingHandler) Respond(c *gin.Context) {
	matchIDStr := c.Param("id")
	userIDStr, _ := c.Get("user_id")

	var req struct {
		Action string `json:"action" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "action required (accept/skip/decline)"})
		return
	}

	validActions := map[string]bool{"accept": true, "skip": true, "decline": true}
	if !validActions[req.Action] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid action"})
		return
	}

	var match struct {
		ID         string
		EventID    string
		GiverID    string
		ReceiverID string
		Status     string
	}
	err := database.DB.QueryRow(
		`SELECT id, event_id, giver_id, receiver_id, status FROM matches WHERE id = $1 AND (giver_id = $2 OR receiver_id = $2)`,
		matchIDStr, userIDStr,
	).Scan(&match.ID, &match.EventID, &match.GiverID, &match.ReceiverID, &match.Status)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "match not found"})
		return
	}
	if match.Status != "proposed" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "match already responded"})
		return
	}

	if req.Action == "accept" {
		now := time.Now()
		_, err = database.DB.Exec(
			`UPDATE matches SET status='accepted', responded_at=$1 WHERE id=$2`,
			now, matchIDStr,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to accept"})
			return
		}

		// Create exchange record
		exchangeID := uuid.New()
		_, err = database.DB.Exec(
			`INSERT INTO exchanges (id, match_id, status) VALUES ($1, $2, 'waiting')`,
			exchangeID, matchIDStr,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create exchange"})
			return
		}

		// Check if both accepted - if so, start the exchange
		var otherAccepted bool
		database.DB.QueryRow(
			`SELECT COUNT(*) = 2 FROM matches WHERE id = $1 AND
			 (SELECT COUNT(*) FROM matches m2 WHERE m2.id = $1 AND m2.status = 'accepted') = 1
			 AND (SELECT COUNT(*) FROM matches m3 WHERE m3.id = $1 AND
			  (SELECT COUNT(*) FROM match_responses WHERE match_id = $1 AND action = 'accept')) = 1`,
			matchIDStr,
		).Scan(&otherAccepted)

		if otherAccepted {
			startTime := time.Now()
			database.DB.Exec(`UPDATE exchanges SET status='active', started_at=$1 WHERE match_id=$2`, startTime, matchIDStr)
			database.DB.Exec(`UPDATE matches SET status='active' WHERE id=$1`, matchIDStr)
			c.JSON(http.StatusOK, gin.H{"status": "accepted", "exchange_started": true, "exchange_id": exchangeID})
		} else {
			c.JSON(http.StatusOK, gin.H{"status": "accepted", "exchange_started": false, "exchange_id": exchangeID})
		}
	} else {
		newStatus := "skipped"
		if req.Action == "decline" {
			newStatus = "declined"
		}
		_, err = database.DB.Exec(
			`UPDATE matches SET status=$1, responded_at=NOW() WHERE id=$2`,
			newStatus, matchIDStr,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": newStatus})
	}
}
