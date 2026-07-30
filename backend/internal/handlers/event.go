package handlers

import (
	"crypto/rand"
	"math/big"
	"net/http"
	"time"

	"giveandget/internal/database"
	"giveandget/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type EventHandler struct{}

func generateJoinCode() string {
	const chars = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	code := ""
	for i := 0; i < 6; i++ {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(chars))))
		code += string(chars[n.Int64()])
	}
	return code
}

func (h *EventHandler) Create(c *gin.Context) {
	userIDStr, _ := c.Get("user_id")
	userID, _ := uuid.Parse(userIDStr.(string))

	var req models.Event
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	req.ID = uuid.New()
	req.OrganizerID = userID
	req.Status = "draft"
	req.JoinCode = generateJoinCode()

	_, err := database.DB.Exec(
		`INSERT INTO events (id, organizer_id, title, description, cover_image_url, venue, event_date,
		 capacity, registration_deadline, num_rounds, round_duration_minutes, visibility, join_code, status)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)`,
		req.ID, req.OrganizerID, req.Title, req.Description, req.CoverImageURL, req.Venue, req.EventDate,
		req.Capacity, req.RegistrationDeadline, req.NumRounds, req.RoundDuration, req.Visibility, req.JoinCode, req.Status,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create event"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"event": req})
}

func (h *EventHandler) List(c *gin.Context) {
	userIDStr, _ := c.Get("user_id")
	rows, err := database.DB.Query(
		`SELECT e.id, e.organizer_id, e.title, e.description, e.cover_image_url, e.venue, e.event_date,
		        e.capacity, e.registration_deadline, e.num_rounds, e.round_duration_minutes, e.visibility,
		        e.join_code, e.status, e.created_at, e.updated_at,
		        u.name as organizer_name
		 FROM events e
		 JOIN users u ON e.organizer_id = u.id
		 WHERE e.status != 'cancelled'
		 ORDER BY e.event_date DESC`,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch events"})
		return
	}
	defer rows.Close()

	type EventWithOrg struct {
		models.Event
		OrganizerName string `json:"organizer_name"`
	}

	var events []EventWithOrg
	for rows.Next() {
		var e EventWithOrg
		if err := rows.Scan(&e.ID, &e.OrganizerID, &e.Title, &e.Description, &e.CoverImageURL, &e.Venue, &e.EventDate,
			&e.Capacity, &e.RegistrationDeadline, &e.NumRounds, &e.RoundDuration, &e.Visibility,
			&e.JoinCode, &e.Status, &e.CreatedAt, &e.UpdatedAt, &e.OrganizerName); err != nil {
			continue
		}
		events = append(events, e)
	}

	// Check if user is a member
	var memberships []string
	if userIDStr != nil {
		rows2, _ := database.DB.Query(
			`SELECT event_id FROM event_memberships WHERE user_id = $1`, userIDStr,
		)
		if rows2 != nil {
			defer rows2.Close()
			for rows2.Next() {
				var eid string
				rows2.Scan(&eid)
				memberships = append(memberships, eid)
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{"events": events, "my_event_ids": memberships})
}

func (h *EventHandler) MyEvents(c *gin.Context) {
	userIDStr, _ := c.Get("user_id")

	rows, err := database.DB.Query(
		`SELECT e.id, e.organizer_id, e.title, e.description, e.cover_image_url, e.venue, e.event_date,
		        e.capacity, e.registration_deadline, e.num_rounds, e.round_duration_minutes, e.visibility,
		        e.join_code, e.status, e.created_at, e.updated_at
		 FROM events e WHERE e.organizer_id = $1 ORDER BY e.created_at DESC`, userIDStr,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch events"})
		return
	}
	defer rows.Close()

	var events []models.Event
	for rows.Next() {
		var e models.Event
		rows.Scan(&e.ID, &e.OrganizerID, &e.Title, &e.Description, &e.CoverImageURL, &e.Venue, &e.EventDate,
			&e.Capacity, &e.RegistrationDeadline, &e.NumRounds, &e.RoundDuration, &e.Visibility,
			&e.JoinCode, &e.Status, &e.CreatedAt, &e.UpdatedAt)
		events = append(events, e)
	}
	c.JSON(http.StatusOK, gin.H{"events": events})
}

func (h *EventHandler) Get(c *gin.Context) {
	eventIDStr := c.Param("id")

	var e models.Event
	var orgName string
	err := database.DB.QueryRow(
		`SELECT e.id, e.organizer_id, e.title, e.description, e.cover_image_url, e.venue, e.event_date,
		        e.capacity, e.registration_deadline, e.num_rounds, e.round_duration_minutes, e.visibility,
		        e.join_code, e.status, e.created_at, e.updated_at, u.name
		 FROM events e JOIN users u ON e.organizer_id = u.id WHERE e.id = $1`, eventIDStr,
	).Scan(&e.ID, &e.OrganizerID, &e.Title, &e.Description, &e.CoverImageURL, &e.Venue, &e.EventDate,
		&e.Capacity, &e.RegistrationDeadline, &e.NumRounds, &e.RoundDuration, &e.Visibility,
		&e.JoinCode, &e.Status, &e.CreatedAt, &e.UpdatedAt, &orgName)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "event not found"})
		return
	}

	// Count members
	var memberCount int
	database.DB.QueryRow(`SELECT COUNT(*) FROM event_memberships WHERE event_id = $1 AND status = 'approved'`, eventIDStr).Scan(&memberCount)

	c.JSON(http.StatusOK, gin.H{"event": e, "organizer_name": orgName, "member_count": memberCount})
}

func (h *EventHandler) Update(c *gin.Context) {
	eventIDStr := c.Param("id")
	userIDStr, _ := c.Get("user_id")

	var req models.Event
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	result, err := database.DB.Exec(
		`UPDATE events SET title=$1, description=$2, cover_image_url=$3, venue=$4, event_date=$5,
		 capacity=$6, registration_deadline=$7, num_rounds=$8, round_duration_minutes=$9,
		 visibility=$10, status=$11, updated_at=NOW()
		 WHERE id=$12 AND organizer_id=$13`,
		req.Title, req.Description, req.CoverImageURL, req.Venue, req.EventDate,
		req.Capacity, req.RegistrationDeadline, req.NumRounds, req.RoundDuration,
		req.Visibility, req.Status, eventIDStr, userIDStr,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update"})
		return
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "event not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "updated"})
}

func (h *EventHandler) UpdateStatus(c *gin.Context) {
	eventIDStr := c.Param("id")
	userIDStr, _ := c.Get("user_id")

	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "status required"})
		return
	}

	validStatuses := map[string]bool{
		"draft": true, "published": true, "registration_open": true,
		"registration_closed": true, "live": true, "paused": true, "completed": true, "cancelled": true,
	}
	if !validStatuses[req.Status] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid status"})
		return
	}

	result, err := database.DB.Exec(
		`UPDATE events SET status=$1, updated_at=NOW() WHERE id=$2 AND organizer_id=$3`,
		req.Status, eventIDStr, userIDStr,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update status"})
		return
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "event not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "status updated"})
}

func (h *EventHandler) Join(c *gin.Context) {
	userIDStr, _ := c.Get("user_id")
	userID, _ := uuid.Parse(userIDStr.(string))

	var req struct {
		EventID  string `json:"event_id"`
		JoinCode string `json:"join_code"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "event_id or join_code required"})
		return
	}

	var eventID string
	if req.EventID != "" {
		eventID = req.EventID
	} else if req.JoinCode != "" {
		err := database.DB.QueryRow(`SELECT id FROM events WHERE join_code = $1`, req.JoinCode).Scan(&eventID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "invalid join code"})
			return
		}
	} else {
		c.JSON(http.StatusBadRequest, gin.H{"error": "event_id or join_code required"})
		return
	}

	var exists bool
	database.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM event_memberships WHERE event_id=$1 AND user_id=$2)`, eventID, userID).Scan(&exists)
	if exists {
		c.JSON(http.StatusConflict, gin.H{"error": "already joined"})
		return
	}

	var event models.Event
	err := database.DB.QueryRow(`SELECT id, status, capacity FROM events WHERE id=$1`, eventID).Scan(&event.ID, &event.Status, &event.Capacity)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "event not found"})
		return
	}

	if event.Status == "registration_closed" || event.Status == "completed" || event.Status == "cancelled" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "event is not accepting registrations"})
		return
	}

	var currentCount int
	database.DB.QueryRow(`SELECT COUNT(*) FROM event_memberships WHERE event_id=$1 AND status='approved'`, eventID).Scan(&currentCount)
	if currentCount >= event.Capacity {
		c.JSON(http.StatusBadRequest, gin.H{"error": "event is full"})
		return
	}

	membershipStatus := "approved"
	if event.Status == "draft" || event.Status == "published" {
		membershipStatus = "pending"
	}

	_, err = database.DB.Exec(
		`INSERT INTO event_memberships (event_id, user_id, status, joined_at) VALUES ($1, $2, $3, NOW())`,
		eventID, userID, membershipStatus,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to join event"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "joined event", "event_id": eventID})
}

func (h *EventHandler) Leave(c *gin.Context) {
	eventIDStr := c.Param("id")
	userIDStr, _ := c.Get("user_id")

	_, err := database.DB.Exec(
		`DELETE FROM event_memberships WHERE event_id=$1 AND user_id=$2`, eventIDStr, userIDStr,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to leave event"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "left event"})
}

func (h *EventHandler) Participants(c *gin.Context) {
	eventIDStr := c.Param("id")

	rows, err := database.DB.Query(
		`SELECT u.id, u.name, u.email, u.photo_url, u.headline, u.organization, u.role, u.location,
		        em.status, em.joined_at, em.approved_at
		 FROM event_memberships em
		 JOIN users u ON em.user_id = u.id
		 WHERE em.event_id = $1
		 ORDER BY em.joined_at`, eventIDStr,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch participants"})
		return
	}
	defer rows.Close()

	type Participant struct {
		User       models.User `json:"user"`
		Status     string      `json:"status"`
		JoinedAt   time.Time   `json:"joined_at"`
		ApprovedAt *time.Time  `json:"approved_at"`
		HasGives   bool        `json:"has_gives"`
		HasGets    bool        `json:"has_gets"`
	}

	var participants []Participant
	for rows.Next() {
		var p Participant
		rows.Scan(&p.User.ID, &p.User.Name, &p.User.Email, &p.User.PhotoURL, &p.User.Headline,
			&p.User.Organization, &p.User.Role, &p.User.Location,
			&p.Status, &p.JoinedAt, &p.ApprovedAt)

		database.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM gives WHERE user_id=$1 AND event_id=$2 AND is_active=true)`,
			p.User.ID, eventIDStr).Scan(&p.HasGives)
		database.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM gets WHERE user_id=$1 AND event_id=$2 AND is_active=true)`,
			p.User.ID, eventIDStr).Scan(&p.HasGets)

		participants = append(participants, p)
	}

	c.JSON(http.StatusOK, gin.H{"participants": participants})
}

func (h *EventHandler) ApproveParticipant(c *gin.Context) {
	eventIDStr := c.Param("id")
	userIDStr := c.Param("userId")

	now := time.Now()
	_, err := database.DB.Exec(
		`UPDATE event_memberships SET status='approved', approved_at=$1 WHERE event_id=$2 AND user_id=$3 AND status='pending'`,
		now, eventIDStr, userIDStr,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to approve"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "participant approved"})
}

func (h *EventHandler) Readiness(c *gin.Context) {
	eventIDStr := c.Param("id")

	var totalApproved, withGives, withGets int
	database.DB.QueryRow(
		`SELECT COUNT(*) FROM event_memberships WHERE event_id=$1 AND status='approved'`, eventIDStr,
	).Scan(&totalApproved)
	database.DB.QueryRow(
		`SELECT COUNT(DISTINCT user_id) FROM gives WHERE event_id=$1 AND is_active=true`, eventIDStr,
	).Scan(&withGives)
	database.DB.QueryRow(
		`SELECT COUNT(DISTINCT user_id) FROM gets WHERE event_id=$1 AND is_active=true`, eventIDStr,
	).Scan(&withGets)

	c.JSON(http.StatusOK, gin.H{
		"total_approved": totalApproved,
		"with_gives":     withGives,
		"with_gets":      withGets,
		"ready":          totalApproved >= 2 && withGives > 0 && withGets > 0,
	})
}
