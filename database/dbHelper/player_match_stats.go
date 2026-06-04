package dbHelper

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func UpdateBatterMatchStats(
	ctx context.Context,
	tx pgx.Tx,
	matchID uuid.UUID,
	playerID uuid.UUID,
	runs int,
	isLegalBall bool,
) error {

	fours := 0
	sixes := 0

	if runs == 4 {
		fours = 1
	}

	if runs == 6 {
		sixes = 1
	}

	query := `
	UPDATE player_match_stats
	SET
		runs = runs + $1,
		balls_faced = balls_faced +
			CASE
				WHEN $2 THEN 1
				ELSE 0
			END,
		fours = fours + $3,
		sixes = sixes + $4,
		updated_at = NOW()
	WHERE match_id = $5
	AND player_id = $6
	`

	tag, err := tx.Exec(
		ctx,
		query,
		runs,
		isLegalBall,
		fours,
		sixes,
		matchID,
		playerID,
	)
	fmt.Println("batting scorecard updated", tag.RowsAffected())
	fmt.Println("UPDATE BATTER")
	fmt.Println("matchID =", matchID)
	fmt.Println("playerID =", playerID)
	fmt.Printf("matchID type = %T\n", matchID)
	fmt.Printf("playerID type = %T\n", playerID)
	return err
}

func UpdateBowlerMatchStats(
	ctx context.Context,
	tx pgx.Tx,
	matchID uuid.UUID,
	playerID uuid.UUID,
	runsConceded int,
	isLegalBall bool,
	isWicket bool,
) error {

	query := `
	UPDATE player_match_stats
	SET
		runs_conceded = runs_conceded + $1,
		overs_bowled = overs_bowled +
			CASE
				WHEN $2 THEN 0.1
				ELSE 0
			END,
		wickets = wickets +
			CASE
				WHEN $3 THEN 1
				ELSE 0
			END,
		updated_at = NOW()
	WHERE match_id = $4
	AND player_id = $5
	`

	tag, err := tx.Exec(
		ctx,
		query,
		runsConceded,
		isLegalBall,
		isWicket,
		matchID,
		playerID,
	)
	fmt.Println("bowling scorecard updated", tag.RowsAffected())

	return err
}

func UpdateFielderMatchStats(
	ctx context.Context,
	tx pgx.Tx,
	matchID uuid.UUID,
	playerID uuid.UUID,
	wicketType string,
) error {
	catches := 0
	runOuts := 0

	if wicketType == "caught" || wicketType == "stumped" {
		catches = 1
	}

	if wicketType == "run_out" {
		runOuts = 1
	}

	if catches == 0 && runOuts == 0 {
		return nil
	}

	query := `
	UPDATE player_match_stats
	SET
		catches = catches + $1,
		run_outs = run_outs + $2,
		updated_at = NOW()
	WHERE match_id = $3
	AND player_id = $4
	`

	_, err := tx.Exec(
		ctx,
		query,
		catches,
		runOuts,
		matchID,
		playerID,
	)

	return err
}

func GetMatchIDFromInning(
	ctx context.Context,
	tx pgx.Tx,
	inningID string,
) (uuid.UUID, error) {

	var matchID uuid.UUID

	err := tx.QueryRow(
		ctx,
		`
		SELECT match_id
		FROM innings
		WHERE id = $1
		`,
		inningID,
	).Scan(&matchID)

	return matchID, err
}
