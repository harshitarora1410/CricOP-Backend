package dbHelper

import (
	"backend/database"
	"backend/models"
)

func GetPlayerMatchStats(
	playerID string,
	matchID string,
) (models.PlayerMatchStatsResponse, error) {

	query := `
	SELECT
		player_id,
		match_id,

		COALESCE(runs, 0) AS runs,
		COALESCE(balls_faced, 0) AS balls_faced,

		COALESCE(fours, 0) AS fours,
		COALESCE(sixes, 0) AS sixes,

		COALESCE(wickets, 0) AS wickets,

		COALESCE(overs_bowled, 0) AS overs_bowled,
		COALESCE(runs_conceded, 0) AS runs_conceded,

		COALESCE(catches, 0) AS catches,
		COALESCE(run_outs, 0) AS run_outs

	FROM player_match_stats
	WHERE player_id = $1
	AND match_id = $2
	`

	var stats models.PlayerMatchStatsResponse
	err := database.DB.Get(&stats, query, playerID, matchID)

	if err != nil {
		return models.PlayerMatchStatsResponse{}, err
	}
	return stats, nil
}

func GetPlayerCareerStats(
	playerID string,
) (models.PlayerCareerStatsResponse, error) {

	query := `
	SELECT
		COUNT(match_id) AS matches,
		COALESCE(SUM(runs), 0) AS runs,
		COALESCE(SUM(balls_faced), 0) AS balls_faced,
		COALESCE(SUM(fours), 0) AS fours,
		COALESCE(SUM(sixes), 0) AS sixes,
		COALESCE(SUM(wickets), 0) AS wickets,
		COALESCE(SUM(overs_bowled), 0) AS overs_bowled,
		COALESCE(SUM(catches), 0) AS catches
	FROM player_match_stats
	WHERE player_id = $1
	`

	var stats models.PlayerCareerStatsResponse
	stats.PlayerID = playerID

	err := database.DB.QueryRow(query, playerID).Scan(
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
