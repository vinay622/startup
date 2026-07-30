package handlers

import (
	"net/http"

	"giveandget/internal/database"
	"giveandget/internal/notify"

	"github.com/gin-gonic/gin"
)

type OrganizerHandler struct{}

func (h *OrganizerHandler) Dashboard(c *gin.Context) {
	eventIDStr := c.Param("id")
	userIDStr, _ := c.Get("user_id")

	// Verify ownership
	var ownerID string
	err := database.DB.QueryRow(`SELECT organizer_id FROM events WHERE id=$1`, eventIDStr).Scan(&ownerID)
	if err != nil || ownerID != userIDStr.(string) {
		c.JSON(http.StatusForbidden, gin.H{"error": "not authorized"})
		return
	}

	var totalRegistrations, approvedParticipants, withGives, withGets int
	var activeSessions, completedExchanges int
	var feedbackRate float64

	database.DB.QueryRow(`SELECT COUNT(*) FROM event_memberships WHERE event_id=$1`, eventIDStr).Scan(&totalRegistrations)
	database.DB.QueryRow(`SELECT COUNT(*) FROM event_memberships WHERE event_id=$1 AND status='approved'`, eventIDStr).Scan(&approvedParticipants)
	database.DB.QueryRow(`SELECT COUNT(DISTINCT user_id) FROM gives WHERE event_id=$1 AND is_active=true`, eventIDStr).Scan(&withGives)
	database.DB.QueryRow(`SELECT COUNT(DISTINCT user_id) FROM gets WHERE event_id=$1 AND is_active=true`, eventIDStr).Scan(&withGets)
	database.DB.QueryRow(`SELECT COUNT(*) FROM exchanges e JOIN matches m ON e.match_id=m.id WHERE m.event_id=$1 AND e.status='active'`, eventIDStr).Scan(&activeSessions)
	database.DB.QueryRow(`SELECT COUNT(*) FROM exchanges e JOIN matches m ON e.match_id=m.id WHERE m.event_id=$1 AND e.status='completed'`, eventIDStr).Scan(&completedExchanges)

	var totalFeedback int
	database.DB.QueryRow(
		`SELECT COUNT(*) FROM feedbacks f JOIN exchanges e ON f.exchange_id=e.id
		 JOIN matches m ON e.match_id=m.id WHERE m.event_id=$1`, eventIDStr,
	).Scan(&totalFeedback)

	if completedExchanges > 0 {
		feedbackRate = float64(totalFeedback) / float64(completedExchanges*2) * 100
	}

	// Unmatched users
	var unmatched int
	database.DB.QueryRow(
		`SELECT COUNT(*) FROM event_memberships em WHERE em.event_id=$1 AND em.status='approved'
		 AND em.user_id NOT IN (
		   SELECT DISTINCT giver_id FROM matches WHERE event_id=$1
		   UNION SELECT DISTINCT receiver_id FROM matches WHERE event_id=$1
		 )`, eventIDStr,
	).Scan(&unmatched)

	// Category analytics
	rows, err := database.DB.Query(
		`SELECT c.name, COUNT(DISTINCT g.id) as give_count, COUNT(DISTINCT gt.id) as get_count
		 FROM categories c
		 LEFT JOIN gives g ON g.category_id = c.id AND g.event_id = $1 AND g.is_active = true
		 LEFT JOIN gets gt ON gt.category_id = c.id AND gt.event_id = $1 AND gt.is_active = true
		 GROUP BY c.name, c.id ORDER BY c.name`, eventIDStr,
	)
	if err == nil {
		defer rows.Close()
	}

	type CategoryStat struct {
		Name      string `json:"name"`
		GiveCount int    `json:"give_count"`
		GetCount  int    `json:"get_count"`
	}
	var categoryStats []CategoryStat
	if rows != nil {
		for rows.Next() {
			var cs CategoryStat
			rows.Scan(&cs.Name, &cs.GiveCount, &cs.GetCount)
			categoryStats = append(categoryStats, cs)
		}
	}

	// Safety reports count
	var openReports int
	database.DB.QueryRow(`SELECT COUNT(*) FROM safety_reports WHERE event_id=$1 AND status='open'`, eventIDStr).Scan(&openReports)

	c.JSON(http.StatusOK, gin.H{
		"total_registrations":   totalRegistrations,
		"approved_participants": approvedParticipants,
		"with_gives":            withGives,
		"with_gets":             withGets,
		"active_sessions":       activeSessions,
		"completed_exchanges":   completedExchanges,
		"feedback_rate":         feedbackRate,
		"unmatched_users":       unmatched,
		"category_analytics":    categoryStats,
		"open_reports":          openReports,
	})
}

func (h *OrganizerHandler) Announcement(c *gin.Context) {
	eventIDStr := c.Param("id")
	userIDStr, _ := c.Get("user_id")

	var ownerID string
	err := database.DB.QueryRow(`SELECT organizer_id FROM events WHERE id=$1`, eventIDStr).Scan(&ownerID)
	if err != nil || ownerID != userIDStr.(string) {
		c.JSON(http.StatusForbidden, gin.H{"error": "not authorized"})
		return
	}

	var req struct {
		Message string `json:"message" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "message required"})
		return
	}

	rows, err := database.DB.Query(
		`SELECT user_id FROM event_memberships WHERE event_id=$1 AND status='approved'`, eventIDStr,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to send announcement"})
		return
	}
	defer rows.Close()

	for rows.Next() {
		var uid string
		rows.Scan(&uid)
		notify.Create(uid, "announcement", "Event Announcement", req.Message, map[string]interface{}{
			"event_id": eventIDStr,
		})
	}

	c.JSON(http.StatusOK, gin.H{"message": "announcement sent"})
}

type AdminHandler struct{}

func (h *AdminHandler) Dashboard(c *gin.Context) {
	var totalUsers, totalEvents, totalReports int
	database.DB.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&totalUsers)
	database.DB.QueryRow(`SELECT COUNT(*) FROM events`).Scan(&totalEvents)
	database.DB.QueryRow(`SELECT COUNT(*) FROM safety_reports WHERE status='open'`).Scan(&totalReports)

	c.JSON(http.StatusOK, gin.H{
		"total_users":   totalUsers,
		"total_events":  totalEvents,
		"open_reports":  totalReports,
	})
}

func (h *AdminHandler) ListReports(c *gin.Context) {
	rows, err := database.DB.Query(
		`SELECT sr.id, sr.reporter_id, sr.reported_id, sr.event_id, sr.category,
		        sr.description, sr.status, sr.created_at,
		        ru.name as reporter_name, rued.name as reported_name
		 FROM safety_reports sr
		 JOIN users ru ON sr.reporter_id = ru.id
		 JOIN users rued ON sr.reported_id = rued.id
		 ORDER BY sr.created_at DESC LIMIT 50`,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch reports"})
		return
	}
	defer rows.Close()

	type AdminReport struct {
		ID           string `json:"id"`
		ReporterName string `json:"reporter_name"`
		ReportedName string `json:"reported_name"`
		Category     string `json:"category"`
		Description  string `json:"description"`
		Status       string `json:"status"`
		CreatedAt    string `json:"created_at"`
	}

	var reports []AdminReport
	for rows.Next() {
		var r AdminReport
		rows.Scan(&r.ID, &r.ReporterName, &r.ReportedName, &r.Category, &r.Description, &r.Status, &r.CreatedAt)
		reports = append(reports, r)
	}
	c.JSON(http.StatusOK, gin.H{"reports": reports})
}

func (h *AdminHandler) ResolveReport(c *gin.Context) {
	reportIDStr := c.Param("id")

	var req struct {
		Action string `json:"action" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "action required"})
		return
	}

	if req.Action == "suspend" {
		var reportedID string
		database.DB.QueryRow(`SELECT reported_id FROM safety_reports WHERE id=$1`, reportIDStr).Scan(&reportedID)
		database.DB.Exec(`UPDATE users SET is_active=false WHERE id=$1`, reportedID)
	}

	_, err := database.DB.Exec(
		`UPDATE safety_reports SET status='resolved' WHERE id=$1`, reportIDStr,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to resolve"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "report resolved"})
}
