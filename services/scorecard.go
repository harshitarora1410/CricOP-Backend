package services

import (
	"backend/database/dbHelper"
	"backend/models"

	"github.com/google/uuid"
)

func GetMatchScorecard(
	matchID uuid.UUID,
) (models.MatchScorecardResponse, error) {

	return dbHelper.GetMatchScorecard(matchID)
}
