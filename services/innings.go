package services

import (
	"backend/database"
	"backend/database/dbHelper"
	"backend/models"
	"errors"
	"fmt"

	"github.com/google/uuid"
)

func StartInning(matchID string, req models.StartInningRequest) (string, error) {

	var target *int
	if req.InningNumber == 2 {
		var state struct {
			CompletedOvers int    `db:"completed_overs"`
			Wickets        int    `db:"wickets"`
			TotalOvers     int    `db:"overs"`
			PlayersPerTeam int    `db:"players_per_team"`
			Inning1Runs    int    `db:"total_runs"`
			BattingTeamID  string `db:"batting_team_id"`
		}

		validationQuery := `
			SELECT i.completed_overs, i.wickets, m.overs, m.players_per_team, i.total_runs, i.batting_team_id
			FROM innings i
			JOIN matches m ON i.match_id = m.id
			WHERE i.match_id = $1 AND i.inning_number = 1
		`
		err := database.DB.Get(&state, validationQuery, matchID)
		if err != nil {
			return "", errors.New("cannot start second inning: first inning records not found")
		}

		var squadSize int
		err = database.DB.Get(&squadSize, `SELECT COUNT(*) FROM match_players WHERE match_id = $1 AND team_id = $2`, matchID, state.BattingTeamID)
		if err != nil {
			squadSize = state.PlayersPerTeam
		}
		maxWickets := state.PlayersPerTeam - 1
		if squadSize > 0 && squadSize-1 < maxWickets {
			maxWickets = squadSize - 1
		}

		isOversQuotaMet := state.CompletedOvers >= state.TotalOvers
		isAllOut := state.Wickets >= maxWickets

		if !isOversQuotaMet && !isAllOut {
			return "", fmt.Errorf("cannot start second inning: first inning is still active (%d/%d overs, %d wickets down)", state.CompletedOvers, state.TotalOvers, state.Wickets)
		}

		t := state.Inning1Runs + 1
		target = &t
	} else if req.InningNumber == 1 {
		return "", errors.New("inning 1 is automatically initialized when creating a match; cannot create manually")
	}

	tx, err := database.DB.Beginx()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	inningID := uuid.New().String()

	if err := dbHelper.UpdateMatchStatusLive(tx, matchID); err != nil {
		return "", err
	}
	if err := dbHelper.CreateInning(tx, inningID, matchID, req, target); err != nil {
		return "", err
	}
	if err := dbHelper.ResetLiveMatchStats(tx, matchID, inningID, req.BattingTeamID, req.BowlingTeamID); err != nil {
		return "", err
	}
	if err := dbHelper.UpdateMatchNewInning(tx, matchID, req.BattingTeamID, req.BowlingTeamID, req.InningNumber); err != nil {
		return "", err
	}
	if err := tx.Commit(); err != nil {
		return "", err
	}
	return inningID, nil
}
