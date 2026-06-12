package dbHelper

import (
	"backend/database"
	"backend/models"
	"context"

	"github.com/google/uuid"
)

func GetInningsState(
	c context.Context,
	inningsID uuid.UUID,
) (*models.InningsState, error) {

	var innings models.InningsState

	query := `
SELECT
i.status,
i.match_id::text AS match_id,
i.batting_team_id::text AS batting_team_id,
i.bowling_team_id::text AS bowling_team_id,
i.total_wickets,
m.allow_solo_batting
FROM innings i
JOIN matches m
ON m.id = i.match_id
WHERE i.id = $1
`

	err := database.DB.Get(&innings, query, inningsID)

	if err != nil {
		return nil, err
	}

	return &innings, nil
}

func GetActivePlayersCount(
	c context.Context,
	matchID string,
	teamID string,
) (int, error) {

	var count int

	query := `
SELECT COUNT(*)
FROM match_players
WHERE match_id = $1
AND team_id = $2
AND is_retired = FALSE
`

	err := database.DB.Get(&count, query, matchID, teamID)

	if err != nil {
		return 0, err
	}

	return count, nil
}
func GetBattingScorecardByInning(
	inningID uuid.UUID,
) ([]models.BattingScorecard, error) {

	query := `
	SELECT
		u.id::text AS player_id,
		u.name AS player_name,
		b.runs,
		b.balls_faced,
		b.fours,
		b.sixes,
		b.is_out,
		b.dismissal_type
	FROM batting_scorecards b
	JOIN users u
		ON u.id = b.player_id
	WHERE b.inning_id = $1
	ORDER BY b.created_at ASC
	`

	batting := []models.BattingScorecard{}
	err := database.DB.Select(&batting, query, inningID)

	return batting, err
}

func GetBowlingScorecardByInning(
	inningID uuid.UUID,
) ([]models.BowlingScorecard, error) {

	query := `
	SELECT
		u.id::text AS player_id,
		u.name AS player_name,
		bs.balls_bowled,
		bs.runs_conceded,
		bs.wickets
	FROM bowling_scorecards bs
	JOIN users u
		ON u.id = bs.player_id
	WHERE bs.inning_id = $1
	ORDER BY bs.created_at ASC
	`

	bowling := []models.BowlingScorecard{}
	err := database.DB.Select(&bowling, query, inningID)

	if err != nil {
		return nil, err
	}

	for i := range bowling {
		bowling[i].OversBowled = float64(bowling[i].BallsBowled/6) + float64(bowling[i].BallsBowled%6)*0.1
	}

	return bowling, nil
}

func GetBattingScorecard(
	matchID string,
) ([]models.BattingScorecard, error) {

	mID, err := uuid.Parse(matchID)
	if err != nil {
		return nil, err
	}

	query := `
	SELECT
		u.id::text AS player_id,
		u.name AS player_name,
		b.runs,
		b.balls_faced,
		b.fours,
		b.sixes,
		b.is_out,
		b.dismissal_type
	FROM batting_scorecards b
	JOIN users u
		ON u.id = b.player_id
	JOIN innings i
		ON i.id = b.inning_id
	WHERE i.match_id = $1
	ORDER BY b.created_at ASC
	`

	batting := []models.BattingScorecard{}
	err = database.DB.Select(&batting, query, mID)

	return batting, err
}

func GetBowlingScorecard(
	matchID string,
) ([]models.BowlingScorecard, error) {

	mID, err := uuid.Parse(matchID)
	if err != nil {
		return nil, err
	}

	query := `
	SELECT
		u.id::text AS player_id,
		u.name AS player_name,
		bs.balls_bowled,
		bs.runs_conceded,
		bs.wickets
	FROM bowling_scorecards bs
	JOIN users u
		ON u.id = bs.player_id
	JOIN innings i
		ON i.id = bs.inning_id
	WHERE i.match_id = $1
	ORDER BY bs.created_at ASC
	`

	bowling := []models.BowlingScorecard{}
	err = database.DB.Select(&bowling, query, mID)

	if err != nil {
		return nil, err
	}

	for i := range bowling {
		bowling[i].OversBowled = float64(bowling[i].BallsBowled/6) + float64(bowling[i].BallsBowled%6)*0.1
	}

	return bowling, nil
}

func GetMatchScorecard(
	matchID string,
) (*models.MatchScorecardResponse, error) {

	mID, err := uuid.Parse(matchID)
	if err != nil {
		return nil, err
	}

	// 1. Get all innings for the match
	type InningInfo struct {
		ID            uuid.UUID `db:"id"`
		InningNumber  int       `db:"inning_number"`
		BattingTeamID uuid.UUID `db:"batting_team_id"`
		TeamName      string    `db:"team_name"`
	}

	var innings []InningInfo
	query := `
		SELECT i.id, i.inning_number, i.batting_team_id, t.name as team_name
		FROM innings i
		JOIN teams t ON t.team_id = i.batting_team_id
		WHERE i.match_id = $1
		ORDER BY i.inning_number ASC
	`
	err = database.DB.Select(&innings, query, mID)
	if err != nil {
		return nil, err
	}

	var inningsScorecards []models.TeamScorecard

	for _, inning := range innings {
		batting, err := GetBattingScorecardByInning(inning.ID)
		if err != nil {
			return nil, err
		}

		bowling, err := GetBowlingScorecardByInning(inning.ID)
		if err != nil {
			return nil, err
		}

		inningsScorecards = append(inningsScorecards, models.TeamScorecard{
			TeamID:   inning.BattingTeamID.String(),
			TeamName: inning.TeamName,
			Batting:  batting,
			Bowling:  bowling,
		})
	}

	return &models.MatchScorecardResponse{
		MatchID: matchID,
		Innings: inningsScorecards,
	}, nil
}
