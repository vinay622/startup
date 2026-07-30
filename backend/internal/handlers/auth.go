package handlers

import (
	"crypto/rand"
	"database/sql"
	"fmt"
	"math/big"
	"net/http"
	"time"

	"giveandget/internal/config"
	"giveandget/internal/database"
	"giveandget/internal/middleware"
	"giveandget/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct {
	Config *config.Config
}

func generateOTP() string {
	code := ""
	for i := 0; i < 6; i++ {
		n, _ := rand.Int(rand.Reader, big.NewInt(10))
		code += fmt.Sprintf("%d", n.Int64())
	}
	return code
}

func (h *AuthHandler) SendOTP(c *gin.Context) {
	var req struct {
		Email string `json:"email" binding:"required,email"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "valid email required"})
		return
	}

	code := generateOTP()
	_, err := database.DB.Exec(
		`INSERT INTO otp_codes (email, code, expires_at) VALUES ($1, $2, NOW() + INTERVAL '5 minutes')`,
		req.Email, code,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate OTP"})
		return
	}

	// In production, send email via SMTP
	// For MVP, return code directly for development
	c.JSON(http.StatusOK, gin.H{"message": "OTP sent", "code": code})
}

func (h *AuthHandler) VerifyOTP(c *gin.Context) {
	var req struct {
		Email string `json:"email" binding:"required,email"`
		Code  string `json:"code" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "email and code required"})
		return
	}

	var otp models.OTPCode
	err := database.DB.QueryRow(
		`SELECT id, email, code, expires_at, used FROM otp_codes
		 WHERE email = $1 AND code = $2 AND used = false AND expires_at > NOW()
		 ORDER BY created_at DESC LIMIT 1`,
		req.Email, req.Code,
	).Scan(&otp.ID, &otp.Email, &otp.Code, &otp.ExpiresAt, &otp.Used)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired OTP"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "verification failed"})
		return
	}

	database.DB.Exec(`UPDATE otp_codes SET used = true WHERE id = $1`, otp.ID)

	var user models.User
	err = database.DB.QueryRow(
		`SELECT id, email, name, is_organizer, is_admin, is_active FROM users WHERE email = $1`, req.Email,
	).Scan(&user.ID, &user.Email, &user.Name, &user.IsOrganizer, &user.IsAdmin, &user.IsActive)

	isNew := false
	if err == sql.ErrNoRows {
		user.ID = uuid.New()
		user.Email = req.Email
		user.IsOrganizer = false
		user.IsAdmin = false
		user.IsActive = true
		_, err = database.DB.Exec(
			`INSERT INTO users (id, email, name, is_organizer, is_admin, is_active) VALUES ($1, $2, '', $3, $4, $5)`,
			user.ID, user.Email, user.IsOrganizer, user.IsAdmin, user.IsActive,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
			return
		}
		isNew = true
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "login failed"})
		return
	}

	token, err := middleware.GenerateToken(user.ID, user.Email, user.IsOrganizer, user.IsAdmin, h.Config.JWTSecret)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "token generation failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token":   token,
		"user":    user,
		"is_new":  isNew,
	})
}

func (h *AuthHandler) GoogleAuth(c *gin.Context) {
	var req struct {
		IDToken string `json:"id_token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id_token required"})
		return
	}

	token, err := jwt.Parse(req.IDToken, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return []byte(h.Config.GoogleClientID), nil
	})
	if err != nil || !token.Valid {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid Google token"})
		return
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token claims"})
		return
	}

	email, _ := claims["email"].(string)
	name, _ := claims["name"].(string)

	var user models.User
	err = database.DB.QueryRow(
		`SELECT id, email, name, is_organizer, is_admin, is_active FROM users WHERE email = $1`, email,
	).Scan(&user.ID, &user.Email, &user.Name, &user.IsOrganizer, &user.IsAdmin, &user.IsActive)

	isNew := false
	if err == sql.ErrNoRows {
		user.ID = uuid.New()
		user.Email = email
		user.Name = name
		user.AuthProvider = "google"
		_, err = database.DB.Exec(
			`INSERT INTO users (id, email, name, auth_provider, is_active) VALUES ($1, $2, $3, 'google', true)`,
			user.ID, user.Email, user.Name,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
			return
		}
		isNew = true
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "login failed"})
		return
	}

	jwtToken, _ := middleware.GenerateToken(user.ID, user.Email, user.IsOrganizer, user.IsAdmin, h.Config.JWTSecret)
	c.JSON(http.StatusOK, gin.H{"token": jwtToken, "user": user, "is_new": isNew})
}

func (h *AuthHandler) RegisterPassword(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required,min=8"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "valid email and password (min 8 chars) required"})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash password"})
		return
	}

	userID := uuid.New()
	_, err = database.DB.Exec(
		`INSERT INTO users (id, email, password_hash, is_active) VALUES ($1, $2, $3, true)`,
		userID, req.Email, string(hash),
	)
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "email already registered"})
		return
	}

	token, _ := middleware.GenerateToken(userID, req.Email, false, false, h.Config.JWTSecret)
	c.JSON(http.StatusCreated, gin.H{"token": token, "user": models.User{ID: userID, Email: req.Email}})
}

func (h *AuthHandler) LoginPassword(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "email and password required"})
		return
	}

	var user models.User
	err := database.DB.QueryRow(
		`SELECT id, email, password_hash, name, is_organizer, is_admin, is_active FROM users WHERE email = $1`,
		req.Email,
	).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Name, &user.IsOrganizer, &user.IsAdmin, &user.IsActive)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "login failed"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
		return
	}

	token, _ := middleware.GenerateToken(user.ID, user.Email, user.IsOrganizer, user.IsAdmin, h.Config.JWTSecret)
	c.JSON(http.StatusOK, gin.H{"token": token, "user": user})
}

func (h *AuthHandler) AppleAuth(c *gin.Context) {
	var req struct {
		IdentityToken string `json:"identity_token" binding:"required"`
		Email         string `json:"email"`
		FullName      string `json:"full_name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "identity_token required"})
		return
	}

	// In production, verify Apple identity token with Apple's public keys
	// For MVP, create/return user based on the decoded token info
	email := req.Email
	name := req.FullName

	if email == "" {
		email = fmt.Sprintf("apple_user_%s@private.apple.com", uuid.New().String()[:8])
	}

	var user models.User
	err := database.DB.QueryRow(
		`SELECT id, email, name, is_organizer, is_admin, is_active FROM users WHERE email = $1`, email,
	).Scan(&user.ID, &user.Email, &user.Name, &user.IsOrganizer, &user.IsAdmin, &user.IsActive)

	isNew := false
	if err == sql.ErrNoRows {
		user.ID = uuid.New()
		user.Email = email
		user.Name = name
		_, err = database.DB.Exec(
			`INSERT INTO users (id, email, name, auth_provider, is_active) VALUES ($1, $2, $3, 'apple', true)`,
			user.ID, user.Email, user.Name,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
			return
		}
		isNew = true
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "login failed"})
		return
	}

	jwtToken, _ := middleware.GenerateToken(user.ID, user.Email, user.IsOrganizer, user.IsAdmin, h.Config.JWTSecret)
	c.JSON(http.StatusOK, gin.H{"token": jwtToken, "user": user, "is_new": isNew})
}

func (h *AuthHandler) GuestAccess(c *gin.Context) {
	userID := uuid.New()
	token, _ := middleware.GenerateToken(userID, "guest_"+userID.String()[:8]+"@guest.giveandget", false, false, h.Config.JWTSecret)
	c.JSON(http.StatusOK, gin.H{"token": token, "user": models.User{ID: userID, Email: "", Name: "Guest"}})
}

func (h *AuthHandler) AcceptPrivacy(c *gin.Context) {
	userID, _ := c.Get("user_id")
	now := time.Now()
	_, err := database.DB.Exec(
		`UPDATE users SET privacy_accepted_at = $1, age_confirmed = true WHERE id = $2`,
		now, userID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "privacy accepted"})
}

func (h *AuthHandler) GetProfile(c *gin.Context) {
	userIDStr, _ := c.Get("user_id")
	userID, _ := uuid.Parse(userIDStr.(string))

	var user models.User
	err := database.DB.QueryRow(
		`SELECT id, email, name, photo_url, headline, organization, role, location, bio,
		        languages, skills, interests, contact_preferences, visibility_settings,
		        is_organizer, is_admin, is_active, age_confirmed, privacy_accepted_at,
		        created_at, updated_at
		 FROM users WHERE id = $1`, userID,
	).Scan(
		&user.ID, &user.Email, &user.Name, &user.PhotoURL, &user.Headline,
		&user.Organization, &user.Role, &user.Location, &user.Bio,
		(*pqStringArray)(&user.Languages), (*pqStringArray)(&user.Skills), (*pqStringArray)(&user.Interests),
		&user.ContactPrefs, &user.Visibility,
		&user.IsOrganizer, &user.IsAdmin, &user.IsActive,
		&user.AgeConfirmed, &user.PrivacyAcceptedAt,
		&user.CreatedAt, &user.UpdatedAt,
	)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": user})
}

func (h *AuthHandler) UpdateProfile(c *gin.Context) {
	userIDStr, _ := c.Get("user_id")
	userID, _ := uuid.Parse(userIDStr.(string))

	var req models.User
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	_, err := database.DB.Exec(
		`UPDATE users SET name=$1, photo_url=$2, headline=$3, organization=$4, role=$5,
		 location=$6, bio=$7, languages=$8, skills=$9, interests=$10,
		 contact_preferences=$11, visibility_settings=$12, updated_at=NOW()
		 WHERE id=$13`,
		req.Name, req.PhotoURL, req.Headline, req.Organization, req.Role,
		req.Location, req.Bio,
		(*pqStringArray)(&req.Languages), (*pqStringArray)(&req.Skills), (*pqStringArray)(&req.Interests),
		req.ContactPrefs, req.Visibility, userID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update profile"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "profile updated"})
}

func (h *AuthHandler) BecomeOrganizer(c *gin.Context) {
	userIDStr, _ := c.Get("user_id")
	userID, _ := uuid.Parse(userIDStr.(string))

	_, err := database.DB.Exec(`UPDATE users SET is_organizer = true WHERE id = $1`, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to upgrade"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "now an organizer"})
}
