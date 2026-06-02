package dbHelper

import (
	"backend/database"
	"backend/models"
	"context"

	"github.com/google/uuid"
)

func GetPlayerMatchStats(
	playerID uuid.UUID,
	matchID uuid.UUID,
) (models.PlayerMatchStatsResponse, error) {

	query := `
	SELECT
		player_id,
		match_id,

		COALESCE(runs, 0),
		COALESCE(balls_faced, 0),

		COALESCE(fours, 0),
		COALESCE(sixes, 0),

		COALESCE(wickets, 0),

		COALESCE(overs_bowled, 0),
		COALESCE(runs_conceded, 0),

		COALESCE(catches, 0),
		COALESCE(run_outs, 0)

	FROM player_match_stats
	WHERE player_id = $1
	AND match_id = $2
	`

	var stats models.PlayerMatchStatsResponse

	err := database.DB.QueryRow(
		context.Background(),
		query,
		playerID,
		matchID,
	).Scan(
		&stats.PlayerID,
		&stats.MatchID,

		&stats.Runs,
		&stats.BallsFaced,

		&stats.Fours,
		&stats.Sixes,

		&stats.Wickets,

		&stats.OversBowled,
		&stats.RunsConceded,

		&stats.Catches,
		&stats.RunOuts,
	)

	if err != nil {
		return models.PlayerMatchStatsResponse{}, err
	}
	return stats, nil
}

func GetPlayerCareerStats(
	playerID uuid.UUID,
) (models.PlayerCareerStatsResponse, error) {

	query := `
	SELECT
		COUNT(match_id),
		COALESCE(SUM(runs), 0),
		COALESCE(SUM(balls_faced), 0),
		COALESCE(SUM(fours), 0),
		COALESCE(SUM(sixes), 0),
		COALESCE(SUM(wickets), 0),
		COALESCE(SUM(overs_bowled), 0),
		COALESCE(SUM(catches), 0)

	FROM player_match_stats
	WHERE player_id = $1
	`

	var stats models.PlayerCareerStatsResponse

	stats.PlayerID = playerID.String()

	err := database.DB.QueryRow(
		context.Background(),
		query,
		playerID,
	).Scan(
		&stats.Matches,
		&stats.Runs,
		&stats.BallsFaced,
		&stats.Fours,
		&stats.Sixes,
		&stats.Wickets,
		&stats.OversBowled,
		&stats.Catches,
	)

	if err != nil {
		return models.PlayerCareerStatsResponse{}, err
	}
	if stats.Matches > 0 {
		stats.BattingAvg =
			float64(stats.Runs) / float64(stats.Matches)
	}
	if stats.BallsFaced > 0 {
		stats.StrikeRate =
			(float64(stats.Runs) * 100) /
				float64(stats.BallsFaced)
	}
	return stats, nil
}
