package services

import (
	"backend/database/dbHelper"
	"backend/models"
	"errors"
)

func CreateMatch(req models.CreateMatchRequest, hostuserId string) (string, error) {
	if req.Team1ID == req.Team2ID {
		return "", errors.New("Team1Id and Team2Id cannot be the same")
	}

	if req.Players_per_team <= 0 {
		return "", errors.New("Players per team must be positive")
	}

	if req.Overs < 1 || req.Overs > 50 {
		return "", errors.New("Overs must be between 1 and 50")
	}

	matchID, err := dbHelper.CreateMatch(req, hostuserId)
	if err != nil {
		return "", err
	}

	return matchID, nil
}

func StartMatchToss(matchID string,
	req models.Toss,
) error {
	if req.TossDecision != "bat" &&
		req.TossDecision != "bowl" {
		return errors.New("Toss decision must be 'bat' or 'bowl'")
	}
	return dbHelper.StartMatchToss(matchID, req.TossWinnerID, req.TossDecision)
}

//func GetAllMatches() ([]models.Match, error) {
//	return dbHelper.GetMatches()
//}

func StartMatch(
	req models.StartMatchRequest,
	hostUserID string,
) (string, error) {
	if req.Overs < 1 || req.Overs > 50 {
		return "", errors.New("Overs must be between 1 and 50")
	}

	return dbHelper.StartMatch(req, hostUserID)
}

func SuperSetupMatch(
	req models.SuperStartMatchRequest,
	hostUserID string,
) (string, error) {
	if req.Overs < 1 || req.Overs > 50 {
		return "", errors.New("Overs must be between 1 and 50")
	}

	return dbHelper.SuperSetupMatch(
		req,
		hostUserID,
	)
}

func GetMatches() ([]models.MatchListResponse, error) {

	matches, err := dbHelper.GetMatches()

	if err != nil {
		return nil, err
	}

	return matches, nil
}

func GetMatchByID(
	matchID string,
) (models.MatchDetailsResponse, error) {

	return dbHelper.GetMatchByID(matchID)
}

func UpdateMatchState(matchID string, strikerID, nonStrikerID, bowlerID *string) error {
	return dbHelper.UpdateMatchState(matchID, strikerID, nonStrikerID, bowlerID)
}
