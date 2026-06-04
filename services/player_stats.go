package services

import (
	"backend/database/dbHelper"
	"backend/models"
)

func GetPlayerMatchStats(
	playerID string,
	matchID string,
) (models.PlayerMatchStatsResponse, error) {

	return dbHelper.GetPlayerMatchStats(
		playerID,
		matchID,
	)
}
func GetPlayerCareerStats(
	playerID string,
) (models.PlayerCareerStatsResponse, error) {

	return dbHelper.GetPlayerCareerStats(
		playerID,
	)
}
