package services

import (
	"backend/database/dbHelper"
	"backend/models"

	"github.com/google/uuid"
)

func GetPlayerMatchStats(
	playerID uuid.UUID,
	matchID uuid.UUID,
) (models.PlayerMatchStatsResponse, error) {

	return dbHelper.GetPlayerMatchStats(
		playerID,
		matchID,
	)
}
