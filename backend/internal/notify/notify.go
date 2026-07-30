package notify

import (
	"giveandget/internal/database"

	"github.com/google/uuid"
)

func Create(userID, notifType, title, body string, data map[string]interface{}) error {
	_, err := database.DB.Exec(
		`INSERT INTO notifications (id, user_id, type, title, body, data)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		uuid.New().String(), userID, notifType, title, body, data,
	)
	return err
}
