package services

import (
	"backend/database/dbHelper"
	"backend/models"
)

func GetLiveMatch(matchID string) (*models.LiveMatchStateResponse, error) {
	return dbHelper.GetLiveMatchState(matchID)
}
