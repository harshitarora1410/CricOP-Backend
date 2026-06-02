package dbHelper

import (
	"backend/models"

	"github.com/google/uuid"
)

func GetMatchScorecard(
	matchID uuid.UUID,
) (models.MatchScorecardResponse, error) {

	batting, err := GetBattingScorecard(matchID)
	if err != nil {
		return models.MatchScorecardResponse{}, err
	}

	bowling, err := GetBowlingScorecard(matchID)
	if err != nil {
		return models.MatchScorecardResponse{}, err
	}

	return models.MatchScorecardResponse{
		MatchID: matchID.String(),
		Batting: batting,
		Bowling: bowling,
	}, nil
}
