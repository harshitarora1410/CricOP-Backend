package dbHelper

import (
	"backend/database"
	"backend/models"
)

func CreateUser(user *models.Users) error {

	query := `
	INSERT INTO users(name, phone_no, password)
	VALUES($1, $2, $3)
	RETURNING id
	`

	return database.DB.Get(&user.ID, query, user.Name, user.PhoneNo, user.Password)
}

func CreatePlayer(user *models.Users, battingStyle string) error {
	tx, err := database.DB.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	queryUser := `
	INSERT INTO users(name, phone_no, password)
	VALUES($1, $2, $3)
	RETURNING id
	`
	err = tx.Get(&user.ID, queryUser, user.Name, user.PhoneNo, user.Password)
	if err != nil {
		return err
	}

	queryStats := `
	INSERT INTO player_stats(user_id, batting_style)
	VALUES($1, $2)
	`
	dbBattingStyle := "right_hand_bat"
	if battingStyle == "left-handed" {
		dbBattingStyle = "left_hand_bat"
	}

	_, err = tx.Exec(queryStats, user.ID, dbBattingStyle)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func GetUserByPhone(phone string) (*models.Users, error) {

	user := models.Users{}
	query := `
	SELECT id, name, phone_no, password
	FROM users
	WHERE phone_no = $1
	`

	err := database.DB.Get(&user, query, phone)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func ResetPassword(phoneNo, hashedPassword string) error {
	query := `
UPDATE users
SET password = $1
WHERE phone_no = $2
`
	_, err := database.DB.Exec(query, hashedPassword, phoneNo)
	return err
}

func GetUsers() ([]models.UserResponse, error) {

	query := `
	SELECT u.id,
	       u.name,
	       u.phone_no,
	       COALESCE(ps.batting_style::text, 'right_hand_bat') AS batting_style
	FROM users u
	LEFT JOIN player_stats ps ON u.id = ps.user_id
	`

	users := []models.UserResponse{}
	err := database.DB.Select(&users, query)

	return users, err
}
