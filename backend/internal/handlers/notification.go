package handlers

import (
	"net/http"

	"giveandget/internal/database"
	"giveandget/internal/notify"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type NotificationHandler struct{}

func (h *NotificationHandler) List(c *gin.Context) {
	userIDStr, _ := c.Get("user_id")

	rows, err := database.DB.Query(
		`SELECT id, type, title, body, data, is_read, created_at
		 FROM notifications WHERE user_id = $1 ORDER BY created_at DESC LIMIT 50`,
		userIDStr,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch notifications"})
		return
	}
	defer rows.Close()

	type NotificationView struct {
		ID        string      `json:"id"`
		Type      string      `json:"type"`
		Title     string      `json:"title"`
		Body      string      `json:"body"`
		Data      interface{} `json:"data"`
		IsRead    bool        `json:"is_read"`
		CreatedAt string      `json:"created_at"`
	}

	var notifications []NotificationView
	for rows.Next() {
		var n NotificationView
		var data interface{}
		rows.Scan(&n.ID, &n.Type, &n.Title, &n.Body, &data, &n.IsRead, &n.CreatedAt)
		n.Data = data
		notifications = append(notifications, n)
	}
	c.JSON(http.StatusOK, gin.H{"notifications": notifications})
}

func (h *NotificationHandler) MarkRead(c *gin.Context) {
	notificationIDStr := c.Param("id")
	userIDStr, _ := c.Get("user_id")

	_, err := database.DB.Exec(
		`UPDATE notifications SET is_read = true WHERE id = $1 AND user_id = $2`,
		notificationIDStr, userIDStr,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to mark as read"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "marked as read"})
}

func (h *NotificationHandler) MarkAllRead(c *gin.Context) {
	userIDStr, _ := c.Get("user_id")

	_, err := database.DB.Exec(
		`UPDATE notifications SET is_read = true WHERE user_id = $1`, userIDStr,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to mark all as read"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "all marked as read"})
}

// CreateNotification creates a notification - used by other services
func CreateNotification(userID, notifType, title, body string, data map[string]interface{}) error {
	_, err := database.DB.Exec(
		`INSERT INTO notifications (id, user_id, type, title, body, data)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		uuid.New(), userID, notifType, title, body, data,
	)
	return err
}

type SafetyHandler struct{}

func (h *SafetyHandler) Report(c *gin.Context) {
	userIDStr, _ := c.Get("user_id")
	userID, _ := uuid.Parse(userIDStr.(string))

	var req struct {
		ReportedID  string `json:"reported_id" binding:"required"`
		EventID     string `json:"event_id"`
		Category    string `json:"category" binding:"required"`
		Description string `json:"description"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "reported_id and category required"})
		return
	}

	validCategories := map[string]bool{
		"harassment": true, "spam": true, "scam": true,
		"discrimination": true, "unsafe_requests": true, "impersonation": true, "other": true,
	}
	if !validCategories[req.Category] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid category"})
		return
	}

	_, err := database.DB.Exec(
		`INSERT INTO safety_reports (id, reporter_id, reported_id, event_id, category, description)
		 VALUES ($1,$2,$3,$4,$5,$6)`,
		uuid.New(), userID, req.ReportedID, req.EventID, req.Category, req.Description,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to submit report"})
		return
	}

	notify.Create(req.ReportedID, "report_filed", "Report Received",
		"Your report has been received and will be reviewed.", nil)

	c.JSON(http.StatusCreated, gin.H{"message": "report submitted"})
}

func (h *SafetyHandler) Block(c *gin.Context) {
	userIDStr, _ := c.Get("user_id")
	userID, _ := uuid.Parse(userIDStr.(string))

	var req struct {
		BlockedID string `json:"blocked_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "blocked_id required"})
		return
	}

	// Remove any existing block first
	database.DB.Exec(`DELETE FROM blocks WHERE blocker_id=$1 AND blocked_id=$2`, userID, req.BlockedID)

	_, err := database.DB.Exec(
		`INSERT INTO blocks (id, blocker_id, blocked_id) VALUES ($1,$2,$3)`,
		uuid.New(), userID, req.BlockedID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to block user"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "user blocked"})
}

func (h *SafetyHandler) Unblock(c *gin.Context) {
	userIDStr, _ := c.Get("user_id")
	blockedIDStr := c.Param("userId")

	_, err := database.DB.Exec(
		`DELETE FROM blocks WHERE blocker_id=$1 AND blocked_id=$2`, userIDStr, blockedIDStr,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to unblock"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "user unblocked"})
}

func (h *SafetyHandler) DeleteAccount(c *gin.Context) {
	userIDStr, _ := c.Get("user_id")

	_, err := database.DB.Exec(`UPDATE users SET is_active=false WHERE id=$1`, userIDStr)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to deactivate account"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "account deactivated"})
}
