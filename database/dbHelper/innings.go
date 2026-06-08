package dbHelper

import (
	"backend/models"
	"database/sql"

	"github.com/jmoiron/sqlx"
)

func UpdateMatchStatusLive(tx *sqlx.Tx, matchID string) error {
	query := `UPDATE matches SET status = 'live' WHERE id = $1`
	_, err := tx.Exec(query, matchID)
	return err
}

func CreateInning(tx *sqlx.Tx, inningID string, matchID string, req models.StartInningRequest, target *int) error {
	query := `
		INSERT INTO innings (id, match_id, inning_number, batting_team_id, bowling_team_id, target)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err := tx.Exec(
		query,
		inningID,
		matchID,
		req.InningNumber,
		req.BattingTeamID,
		req.BowlingTeamID,
		target,
	)
	return err
}

func ResetLiveMatchStats(
	tx *sqlx.Tx,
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
	_, err := tx.Exec(query, inningID, battingTeamID, bowlingTeamID, matchID)
	return err
}

func UpdateMatchNewInning(
	tx *sqlx.Tx,
	matchID string,
	battingTeamID string,
	bowlingTeamID string,
	inningNumber int,
) error {
	query := `
	UPDATE matches
	SET batting_team_id = $1,
	    bowling_team_id = $2,
	    striker_id = NULL,
	    non_striker_id = NULL,
	    current_bowler_id = NULL,
	    current_inning = $3
	WHERE id = $4
	`
	_, err := tx.Exec(query, battingTeamID, bowlingTeamID, inningNumber, matchID)
	return err
}
func GetLegalBalls(tx *sqlx.Tx, inningID string) (int, error) {
	var legalBalls int
	query := `
	SELECT legal_balls
	FROM live_match_stats
	WHERE innings_id = $1
	`

	err := tx.Get(&legalBalls, query, inningID)
	if err == sql.ErrNoRows {
		var state struct {
			MatchID       string `db:"match_id"`
			BattingTeamID string `db:"batting_team_id"`
			BowlingTeamID string `db:"bowling_team_id"`
		}

		err = tx.Get(&state, `
			SELECT match_id::text, batting_team_id::text, bowling_team_id::text 
			FROM innings WHERE id = $1
		`, inningID)

		if err != nil {
			return 0, err
		}

		_, err = tx.Exec(`
			INSERT INTO live_match_stats (match_id, innings_id, batting_team_id, bowling_team_id)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (match_id) DO UPDATE SET innings_id = EXCLUDED.innings_id
		`, state.MatchID, inningID, state.BattingTeamID, state.BowlingTeamID)

		if err != nil {
			return 0, err
		}

		return 0, nil
	}

	return legalBalls, err
}
