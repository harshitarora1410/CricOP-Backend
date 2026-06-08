package models

type SignupRequest struct {
	Name     string `json:"name" binding:"required"`
	PhoneNo  string `json:"phone_no" binding:"required"`
	Password string `json:"password" binding:"required"`
}

//type Login struct {
//	Username string `json:"username"`
//	Password string `json:"password"`
//}

type Users struct {
	ID       string `json:"id" db:"id"`
	Name     string `json:"name" db:"name"`
	PhoneNo  string `json:"phone_no" db:"phone_no"`
	Password string `json:"-" db:"password"`
}

type PasswordRequest struct {
	PhoneNo  string `json:"phone_no" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type UserResponse struct {
	ID      string `json:"id" db:"id"`
	Name    string `json:"name" db:"name"`
	PhoneNo string `json:"phone_no" db:"phone_no"`
	TeamID  string `json:"team_id,omitempty" db:"team_id"`
}
