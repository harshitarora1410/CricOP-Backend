package models

import (
	"time"
)

type CreateTeamRequest struct {
	Name string `json:"name" binding:"required"`
}

type AddPlayersToTeamRequest struct {
	PlayerIDs []string `json:"player_ids" binding:"required"`
}

type Team struct {
	ID        string    `db:"team_id" json:"id"`
	Name      string    `db:"name" json:"name" binding:"required"`
	CreatedBy string    `db:"created_by" json:"created_by"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}
