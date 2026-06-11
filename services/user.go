package services

import (
	"backend/database/dbHelper"
	"backend/models"

	"golang.org/x/crypto/bcrypt"
)

func ResetPassword(phoneNo string, newPassword string) error {
	hashedpassword, err := bcrypt.GenerateFromPassword(
		[]byte(newPassword), bcrypt.DefaultCost,
	)
	if err != nil {
		return err
	}
	return dbHelper.ResetPassword(phoneNo, string(hashedpassword))
}

func GetUsers() ([]models.UserResponse, error) {
	users, err := dbHelper.GetUsers()
	if err != nil {
		return nil, err
	}

	for i := range users {
		if users[i].BattingStyle == "right_hand_bat" {
			users[i].BattingStyle = "right-handed"
		} else if users[i].BattingStyle == "left_hand_bat" {
			users[i].BattingStyle = "left-handed"
		}
	}

	return users, nil
}

func CreatePlayer(req models.CreatePlayerRequest) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	user := &models.Users{
		Name:     req.Name,
		PhoneNo:  req.PhoneNo,
		Password: string(hashedPassword),
	}

	err = dbHelper.CreatePlayer(user, req.BattingStyle)
	if err != nil {
		return "", err
	}

	return user.ID, nil
}
