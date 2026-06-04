package dbHelper

import (
	"backend/models"
	"context"

	"github.com/jackc/pgx/v5"
)

func UpdateMatchStatusLive(ctx context.Context, tx pgx.Tx, matchID string) error {
	query := `UPDATE matches SET status = 'live' WHERE id = $1`
	_, err := tx.Exec(ctx, query, matchID)
	return err
}

func CreateInning(ctx context.Context, tx pgx.Tx, inningID string, matchID string, req models.StartInningRequest) error {
	query := `
		INSERT INTO innings (id, match_id, inning_number, batting_team_id, bowling_team_id)
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err := tx.Exec(
		ctx,
		query,
		inningID,
		matchID,
		req.InningNumber,
		req.BattingTeamID,
		req.BowlingTeamID,
	)
	return err
}

func ResetLiveMatchStats(
	ctx context.Context,
	tx pgx.Tx,
	matchID string,
	inningID string,
	battingTeamID string,
	bowlingTeamID string,
) error {
	query := `
	UPDATE live_match_stats
	SET innings_id = $1,
	    batting_team_id = $2,
	    bowling_team_id = $3,
	    striker_id = NULL,
	    non_striker_id = NULL,
	    bowler_id = NULL,
	    current_score = 0,
	    wickets = 0,
	    legal_balls = 0,
	    current_over = 0,
	    last_updated = NOW()
	WHERE match_id = $4
	`
	_, err := tx.Exec(ctx, query, inningID, battingTeamID, bowlingTeamID, matchID)
	return err
}

func UpdateMatchNewInning(
	ctx context.Context,
	tx pgx.Tx,
	matchID string,
	battingTeamID string,
	bowlingTeamID string,
) error {
	query := `
	UPDATE matches
	SET batting_team_id = $1,
	    bowling_team_id = $2,
	    striker_id = NULL,
	    non_striker_id = NULL,
	    current_bowler_id = NULL
	WHERE id = $3
	`
	_, err := tx.Exec(ctx, query, battingTeamID, bowlingTeamID, matchID)
	return err
}
func GetLegalBalls(ctx context.Context, tx pgx.Tx, inningID string) (int, error) {
	var legalBalls int
	query := `
	SELECT legal_balls
	FROM live_match_stats
	WHERE innings_id = $1
	FOR UPDATE
	`

	err := tx.QueryRow(ctx, query, inningID).Scan(&legalBalls)
	return legalBalls, err
}
