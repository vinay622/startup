package handlers

import (
	"net/http"

	"giveandget/internal/database"
	"giveandget/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/lib/pq"
)

type CategoryHandler struct{}

func (h *CategoryHandler) ListCategories(c *gin.Context) {
	rows, err := database.DB.Query(`SELECT id, name, slug, created_at FROM categories ORDER BY name`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch categories"})
		return
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var cat models.Category
		if err := rows.Scan(&cat.ID, &cat.Name, &cat.Slug, &cat.CreatedAt); err != nil {
			continue
		}
		categories = append(categories, cat)
	}
	c.JSON(http.StatusOK, gin.H{"categories": categories})
}

type GiveHandler struct{}

func (h *GiveHandler) Create(c *gin.Context) {
	userIDStr, _ := c.Get("user_id")
	userID, _ := uuid.Parse(userIDStr.(string))

	var req models.Give
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	req.ID = uuid.New()
	req.UserID = userID
	req.IsActive = true

	var eventExists bool
	database.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM events WHERE id = $1)`, req.EventID).Scan(&eventExists)
	if !eventExists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "event not found"})
		return
	}

	_, err := database.DB.Exec(
		`INSERT INTO gives (id, user_id, event_id, title, description, category_id, time_required, format, tags, experience, availability, is_active)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
		req.ID, req.UserID, req.EventID, req.Title, req.Description, req.CategoryID,
		req.TimeRequired, req.Format, pq.StringArray(req.Tags), req.Experience, req.Availability, true,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create give"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"give": req})
}

func (h *GiveHandler) ListByEvent(c *gin.Context) {
	eventIDStr := c.Param("id")
	rows, err := database.DB.Query(
		`SELECT g.id, g.user_id, g.event_id, g.title, g.description, g.category_id, g.time_required, g.format,
		        g.tags, g.experience, g.availability, g.is_active, g.created_at, g.updated_at
		 FROM gives g WHERE g.event_id = $1 AND g.is_active = true`, eventIDStr,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch gives"})
		return
	}
	defer rows.Close()

	var gives []models.Give
	for rows.Next() {
		var g models.Give
		if err := rows.Scan(&g.ID, &g.UserID, &g.EventID, &g.Title, &g.Description, &g.CategoryID,
			&g.TimeRequired, &g.Format, (*pqStringArray)(&g.Tags), &g.Experience, &g.Availability,
			&g.IsActive, &g.CreatedAt, &g.UpdatedAt); err != nil {
			continue
		}
		gives = append(gives, g)
	}
	c.JSON(http.StatusOK, gin.H{"gives": gives})
}

func (h *GiveHandler) Update(c *gin.Context) {
	giveIDStr := c.Param("id")
	userIDStr, _ := c.Get("user_id")
	userID, _ := uuid.Parse(userIDStr.(string))

	var req models.Give
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	result, err := database.DB.Exec(
		`UPDATE gives SET title=$1, description=$2, category_id=$3, time_required=$4, format=$5,
		 tags=$6, experience=$7, availability=$8, updated_at=NOW()
		 WHERE id=$9 AND user_id=$10`,
		req.Title, req.Description, req.CategoryID, req.TimeRequired, req.Format,
		pq.StringArray(req.Tags), req.Experience, req.Availability, giveIDStr, userID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update"})
		return
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "give not found or not owned by you"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "updated"})
}

func (h *GiveHandler) Delete(c *gin.Context) {
	giveIDStr := c.Param("id")
	userIDStr, _ := c.Get("user_id")
	userID, _ := uuid.Parse(userIDStr.(string))

	result, err := database.DB.Exec(
		`UPDATE gives SET is_active=false WHERE id=$1 AND user_id=$2`, giveIDStr, userID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete"})
		return
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "give not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

type GetHandler struct{}

func (h *GetHandler) Create(c *gin.Context) {
	userIDStr, _ := c.Get("user_id")
	userID, _ := uuid.Parse(userIDStr.(string))

	var req models.Get
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	req.ID = uuid.New()
	req.UserID = userID
	req.IsActive = true

	_, err := database.DB.Exec(
		`INSERT INTO gets (id, user_id, event_id, title, description, category_id, desired_outcome, discussion_time, urgency, context, tags, is_active)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
		req.ID, req.UserID, req.EventID, req.Title, req.Description, req.CategoryID,
		req.DesiredOutcome, req.DiscussionTime, req.Urgency, req.Context, pq.StringArray(req.Tags), true,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create get"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"get": req})
}

func (h *GetHandler) ListByEvent(c *gin.Context) {
	eventIDStr := c.Param("id")
	rows, err := database.DB.Query(
		`SELECT g.id, g.user_id, g.event_id, g.title, g.description, g.category_id, g.desired_outcome,
		        g.discussion_time, g.urgency, g.context, g.tags, g.is_active, g.created_at, g.updated_at
		 FROM gets g WHERE g.event_id = $1 AND g.is_active = true`, eventIDStr,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch gets"})
		return
	}
	defer rows.Close()

	var gets []models.Get
	for rows.Next() {
		var g models.Get
		if err := rows.Scan(&g.ID, &g.UserID, &g.EventID, &g.Title, &g.Description, &g.CategoryID,
			&g.DesiredOutcome, &g.DiscussionTime, &g.Urgency, &g.Context, (*pqStringArray)(&g.Tags),
			&g.IsActive, &g.CreatedAt, &g.UpdatedAt); err != nil {
			continue
		}
		gets = append(gets, g)
	}
	c.JSON(http.StatusOK, gin.H{"gets": gets})
}

func (h *GetHandler) Update(c *gin.Context) {
	getIDStr := c.Param("id")
	userIDStr, _ := c.Get("user_id")
	userID, _ := uuid.Parse(userIDStr.(string))

	var req models.Get
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	result, err := database.DB.Exec(
		`UPDATE gets SET title=$1, description=$2, category_id=$3, desired_outcome=$4,
		 discussion_time=$5, urgency=$6, context=$7, tags=$8, updated_at=NOW()
		 WHERE id=$9 AND user_id=$10`,
		req.Title, req.Description, req.CategoryID, req.DesiredOutcome,
		req.DiscussionTime, req.Urgency, req.Context, pq.StringArray(req.Tags), getIDStr, userID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update"})
		return
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "get not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "updated"})
}

func (h *GetHandler) Delete(c *gin.Context) {
	getIDStr := c.Param("id")
	userIDStr, _ := c.Get("user_id")
	userID, _ := uuid.Parse(userIDStr.(string))

	result, err := database.DB.Exec(
		`UPDATE gets SET is_active=false WHERE id=$1 AND user_id=$2`, getIDStr, userID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete"})
		return
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "get not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}
