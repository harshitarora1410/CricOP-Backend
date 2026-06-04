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
i.match_id::text,
i.batting_team_id::text,
i.bowling_team_id::text,
i.total_wickets,
m.allow_solo_batting
FROM innings i
JOIN matches m
ON m.id = i.match_id
WHERE i.id = $1
`

	err := database.DB.QueryRow(
		c,
		query,
		inningsID,
	).Scan(
		&innings.Status,
		&innings.MatchID,
		&innings.BattingTeamID,
		&innings.BowlingTeamID,
		&innings.TotalWickets,
		&innings.AllowSoloBatting,
	)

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

	err := database.DB.QueryRow( // use get select and excs
		c,
		query,
		matchID,
		teamID,
	).Scan(&count)

	if err != nil {
		return 0, err
	}

	return count, nil
}
func GetBattingScorecard(
	matchID string,
) ([]models.BattingScorecard, error) {

	query := `
	SELECT
		u.id::text,
		u.name,
		b.runs,
		b.balls_faced,
		b.fours,
		b.sixes
	FROM batting_scorecards b
	JOIN users u
		ON u.id = b.player_id
	JOIN innings i
		ON i.id = b.inning_id
	WHERE i.match_id = $1
	ORDER BY b.runs DESC
	`

	rows, err := database.DB.Query(
		context.Background(),
		query,
		matchID,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()
	batting := []models.BattingScorecard{}
	for rows.Next() {
		var player models.BattingScorecard
		err := rows.Scan(
			&player.PlayerID,
			&player.PlayerName,
			&player.Runs,
			&player.BallsFaced,
			&player.Fours,
			&player.Sixes,
		)
		if err != nil {
			return nil, err
		}

		batting = append(
			batting,
			player,
		)
	}
	return batting, nil
}

func GetBowlingScorecard(
	matchID string,
) ([]models.BowlingScorecard, error) {

	query := `
	SELECT
		u.id::text,
		u.name,
		bs.overs,
		bs.runs_conceded,
		bs.wickets
	FROM bowling_scorecards bs
	JOIN users u
		ON u.id = bs.player_id
	JOIN innings i
		ON i.id = bs.inning_id
	WHERE i.match_id = $1
	ORDER BY bs.wickets DESC
	`

	rows, err := database.DB.Query(
		context.Background(),
		query,
		matchID,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()
	bowling := []models.BowlingScorecard{}
	for rows.Next() {
		var player models.BowlingScorecard
		err := rows.Scan(
			&player.PlayerID,
			&player.PlayerName,
			&player.OversBowled,
			&player.RunsConceded,
			&player.Wickets,
		)
		if err != nil {
			return nil, err
		}
		bowling = append(
			bowling,
			player,
		)
	}
	return bowling, nil
}
func GetMatchScorecard(
	matchID string,
) (*models.MatchScorecardResponse, error) {

	batting, err := GetBattingScorecard(matchID)
	if err != nil {
		return nil, err
	}

	bowling, err := GetBowlingScorecard(matchID)
	if err != nil {
		return nil, err
	}

	return &models.MatchScorecardResponse{
		MatchID: matchID,
		Batting: batting,
		Bowling: bowling,
	}, nil
}
