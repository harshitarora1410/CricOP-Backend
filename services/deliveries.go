package services

import (
	"backend/database"
	"backend/database/dbHelper"
	"backend/models"
	"fmt"
	"time"

	"github.com/google/uuid"
)

func RecordDelivery(
	inningID string,
	req models.RecordDeliveryRequest,
) error {

	tx, err := database.DB.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var state struct {
		InningNumber       int    `db:"inning_number"`
		CompletedOvers     int    `db:"completed_overs"`
		BallsInCurrentOver int    `db:"balls_in_current_over"`
		Wickets            int    `db:"wickets"`
		MatchTotalOvers    int    `db:"match_total_overs"`
		PlayersPerTeam     int    `db:"players_per_team"`
		BattingTeamID      string `db:"batting_team_id"`
		MatchID            string `db:"match_id"`
	}

	queryState := `
		SELECT i.inning_number, i.completed_overs, i.balls_in_current_over, i.wickets,
		       i.batting_team_id::text, m.overs AS match_total_overs, m.players_per_team, m.id::text AS match_id
		FROM innings i
		JOIN matches m ON i.match_id = m.id
		WHERE i.id = $1
	`
	err = tx.Get(&state, queryState, inningID)
	if err != nil {
		return err
	}

	var squadSize int
	err = tx.Get(&squadSize, `SELECT COUNT(*) FROM match_players WHERE match_id = $1 AND team_id = $2`, state.MatchID, state.BattingTeamID)
	if err != nil {
		squadSize = state.PlayersPerTeam
	}
	maxWickets := state.PlayersPerTeam - 1
	if squadSize > 0 && squadSize-1 < maxWickets {
		maxWickets = squadSize - 1
	}
	isAllOut := state.Wickets >= maxWickets
	isOversFinished := state.CompletedOvers >= state.MatchTotalOvers && state.BallsInCurrentOver == 0

	if isAllOut || isOversFinished {
		return fmt.Errorf("inning already finished")
	}

	legalBalls, err := dbHelper.GetLegalBalls(
		tx,
		inningID,
	)
	if err != nil {
		return err
	}

	totalRuns := req.RunsBat + req.Extras
	isLegalDelivery := true
	if req.ExtraType != nil &&
		(*req.ExtraType == "wide" ||
			*req.ExtraType == "no_ball") {

		isLegalDelivery = false
	}

	parsedInningID, err := uuid.Parse(inningID)
	if err != nil {
		return err
	}

	if req.ExtraType != nil && *req.ExtraType == "" {
		req.ExtraType = nil
	}
	if req.WicketType != nil && *req.WicketType == "" {
		req.WicketType = nil
	}

	overNumber := legalBalls / 6
	var ballNumber int
	err = tx.Get(&ballNumber, `SELECT COUNT(*) FROM deliveries WHERE inning_id = $1 AND over_number = $2`, inningID, overNumber)
	if err != nil {
		return err
	}
	ballNumber++

	delivery := models.DeliveryRecord{
		InningID:        parsedInningID,
		OverNumber:      overNumber,
		BallNumber:      ballNumber,
		StrikerID:       req.StrikerID,
		NonStrikerID:    req.NonStrikerID,
		BowlerID:        req.BowlerID,
		RunsBat:         req.RunsBat,
		Extras:          req.Extras,
		ExtraType:       req.ExtraType,
		TotalRuns:       totalRuns,
		Wicket:          req.Wicket,
		WicketType:      req.WicketType,
		FielderID:       req.FielderID,
		PlayerOutID:     req.PlayerOutID,
		IsFreeHit:       req.IsFreeHit,
		IsLegalDelivery: isLegalDelivery,
	}

	err = dbHelper.InsertDelivery(
		tx,
		delivery,
	)
	if err != nil {
		return err
	}

	err = dbHelper.UpdateInningStats(
		tx,
		inningID,
		totalRuns,
		req.Extras,
		isLegalDelivery,
		req.Wicket,
		legalBalls,
	)
	if err != nil {
		return err
	}

	err = dbHelper.UpdateLiveMatchStats(
		tx,
		inningID,
		totalRuns,
		req.Wicket,
		isLegalDelivery,
	)
	if err != nil {
		return err
	}

	isLegalForBatter := isLegalDelivery
	if req.ExtraType != nil &&
		*req.ExtraType == "no_ball" {
		isLegalForBatter = true
	}

	isStrikerOut := false
	var dismissal *string
	if req.Wicket &&
		req.PlayerOutID != nil &&
		*req.PlayerOutID == req.StrikerID {
		isStrikerOut = true
		dismissal = req.WicketType
	}

	err = dbHelper.UpdateBattingScorecard(
		tx,
		inningID,
		req.StrikerID,
		req.RunsBat,
		isLegalForBatter,
		isStrikerOut,
		dismissal,
	)
	if err != nil {
		return err
	}

	if req.Wicket &&
		req.PlayerOutID != nil &&
		req.NonStrikerID != nil &&
		*req.PlayerOutID == *req.NonStrikerID {

		err = dbHelper.UpdateBattingScorecard(
			tx,
			inningID,
			*req.NonStrikerID,
			0,
			false,
			true,
			req.WicketType,
		)
		if err != nil {
			return err
		}
	}

	err = dbHelper.UpdateBowlingScorecard(
		tx,
		inningID,
		req.BowlerID,
		totalRuns,
		isLegalDelivery,
		req.Wicket,
		req.WicketType,
	)
	matchID, err := dbHelper.GetMatchIDFromInning(
		tx,
		inningID,
	)

	if err != nil {
		return err
	}
	err = dbHelper.UpdateBatterMatchStats(
		tx,
		matchID,
		req.StrikerID,
		req.RunsBat,
		isLegalForBatter,
	)
	if err != nil {
		return err
	}

	if req.Wicket && req.PlayerOutID != nil && req.NonStrikerID != nil && *req.PlayerOutID == *req.NonStrikerID {
		err = dbHelper.UpdateBatterMatchStats(
			tx,
			matchID,
			*req.NonStrikerID,
			0,
			false,
		)
		if err != nil {
			return err
		}

		_, err = tx.Exec(`UPDATE matches SET non_striker_id = NULL WHERE id = $1`, matchID)
		if err != nil {
			return err
		}
		_, err = tx.Exec(`UPDATE live_match_stats SET non_striker_id = NULL WHERE match_id = $1`, matchID)
		if err != nil {
			return err
		}
	}

	if isStrikerOut {
		_, err = tx.Exec(`UPDATE matches SET striker_id = NULL WHERE id = $1`, matchID)
		if err != nil {
			return err
		}
		_, err = tx.Exec(`UPDATE live_match_stats SET striker_id = NULL WHERE match_id = $1`, matchID)
		if err != nil {
			return err
		}
	}

	isBowlerWicket := req.Wicket &&
		req.WicketType != nil &&
		*req.WicketType != "run_out" &&
		*req.WicketType != "retired_hurt" &&
		*req.WicketType != "retired_out" &&
		*req.WicketType != "obstructing_the_field" &&
		*req.WicketType != "timed_out"

	err = dbHelper.UpdateBowlerMatchStats(
		tx,
		matchID,
		req.BowlerID,
		totalRuns,
		isLegalDelivery,
		isBowlerWicket,
	)
	if err != nil {
		return err
	}

	if req.Wicket && req.FielderID != nil && req.WicketType != nil {
		err = dbHelper.UpdateFielderMatchStats(
			tx,
			matchID,
			*req.FielderID,
			*req.WicketType,
		)
		if err != nil {
			return err
		}
	}

	rotateDueToRuns := req.RunsBat%2 != 0

	nextLegalBalls := legalBalls

	if isLegalDelivery {
		nextLegalBalls++
	}

	rotateDueToOverEnd :=
		isLegalDelivery &&
			nextLegalBalls%6 == 0

	if rotateDueToRuns != rotateDueToOverEnd {

		err = dbHelper.RotateStrike(
			tx,
			inningID,
		)
		if err != nil {
			return err
		}
	}

	_, err = dbHelper.CheckAndConcludeMatch(
		tx,
		inningID,
	)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func UndoLastBall(matchID string) error {
	tx, err := database.DB.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var lastBall struct {
		ID              uuid.UUID
		InningID        uuid.UUID
		OverNumber      int
		BallNumber      int
		StrikerID       uuid.UUID
		NonStrikerID    *uuid.UUID
		BowlerID        uuid.UUID
		RunsBat         int
		Extras          int
		ExtraType       *string
		TotalRuns       int
		Wicket          bool
		WicketType      *string
		FielderID       *uuid.UUID
		PlayerOutID     *uuid.UUID
		IsFreeHit       bool
		CreatedAt       time.Time
		IsLegalDelivery bool
	}

	query := `
		SELECT 
			id,
			inning_id,
			over_number,
			ball_number,
			striker_id,
			non_striker_id, 
			bowler_id,
			runs_bat,
			extras,
			extra_type,
			total_runs,
			wicket, 
			wicket_type,
			fielder_id,
			player_out_id,
			is_free_hit,
			created_at,
			is_legal_delivery
		FROM deliveries
		WHERE inning_id IN (SELECT id FROM innings WHERE match_id = $1)
		ORDER BY created_at DESC
		LIMIT 1
	`
	row := tx.QueryRow(query, matchID)
	err = row.Scan(
		&lastBall.ID,
		&lastBall.InningID,
		&lastBall.OverNumber,
		&lastBall.BallNumber,
		&lastBall.StrikerID,
		&lastBall.NonStrikerID,
		&lastBall.BowlerID,
		&lastBall.RunsBat,
		&lastBall.Extras,
		&lastBall.ExtraType,
		&lastBall.TotalRuns,
		&lastBall.Wicket,
		&lastBall.WicketType,
		&lastBall.FielderID,
		&lastBall.PlayerOutID,
		&lastBall.IsFreeHit,
		&lastBall.CreatedAt,
		&lastBall.IsLegalDelivery,
	)

	if err != nil {
		return fmt.Errorf("no deliveries found to undo: %w", err)
	}

	isLegal := lastBall.IsLegalDelivery

	var legalBalls int
	err = tx.Get(&legalBalls, `SELECT legal_balls FROM live_match_stats WHERE match_id = $1`, matchID)
	if err != nil {
		return err
	}

	if isLegal {
		legalBalls--
	}

	completedOvers := legalBalls / 6
	ballsInOver := legalBalls % 6
	oversFloat := float64(completedOvers) + float64(ballsInOver)*0.1

	wicketCount := 0
	if lastBall.Wicket {
		wicketCount = 1
	}

	_, err = tx.Exec(`
		UPDATE innings
		SET total_runs = total_runs - $1,
		    extras = extras - $2,
		    wickets = wickets - $3,
		    completed_overs = $4,
		    balls_in_current_over = $5,
		    overs = $6
		WHERE id = $7
	`, lastBall.TotalRuns, lastBall.Extras, wicketCount, completedOvers, ballsInOver, oversFloat, lastBall.InningID)
	if err != nil {
		return err
	}

	_, err = tx.Exec(`
		UPDATE live_match_stats
		SET current_score = current_score - $1,
		    wickets = wickets - $2,
		    legal_balls = $3,
		    current_over = $4,
		    striker_id = $5,
		    non_striker_id = $6,
		    bowler_id = $7,
		    last_updated = NOW()
		WHERE match_id = $8
	`, lastBall.TotalRuns, wicketCount, legalBalls, completedOvers, lastBall.StrikerID, lastBall.NonStrikerID, lastBall.BowlerID, matchID)
	if err != nil {
		return err
	}

	_, err = tx.Exec(`
		UPDATE matches
		SET striker_id = $1,
		    non_striker_id = $2,
		    current_bowler_id = $3,
		    status = 'live'
		WHERE id = $4
	`, lastBall.StrikerID, lastBall.NonStrikerID, lastBall.BowlerID, matchID)
	if err != nil {
		return err
	}

	ballsFaced := 0
	if isLegal || (lastBall.ExtraType != nil && *lastBall.ExtraType == "no_ball") {
		ballsFaced = 1
	}
	fours, sixes := 0, 0
	if lastBall.RunsBat == 4 {
		fours = 1
	}
	if lastBall.RunsBat == 6 {
		sixes = 1
	}

	_, err = tx.Exec(`
		UPDATE batting_scorecards
		SET runs = runs - $1,
		    balls_faced = balls_faced - $2,
		    fours = fours - $3,
		    sixes = sixes - $4,
		    is_out = FALSE,
		    dismissal_type = NULL
		WHERE inning_id = $5 AND player_id = $6
	`, lastBall.RunsBat, ballsFaced, fours, sixes, lastBall.InningID, lastBall.StrikerID)
	if err != nil {
		return err
	}

	if lastBall.Wicket && lastBall.PlayerOutID != nil && *lastBall.PlayerOutID != lastBall.StrikerID {
		_, err = tx.Exec(`
			UPDATE batting_scorecards
			SET is_out = FALSE,
			    dismissal_type = NULL
			WHERE inning_id = $1 AND player_id = $2
		`, lastBall.InningID, *lastBall.PlayerOutID)
		if err != nil {
			return err
		}
	}

	bowlerWicket := 0
	if lastBall.Wicket && lastBall.WicketType != nil &&
		*lastBall.WicketType != "run_out" &&
		*lastBall.WicketType != "retired_hurt" &&
		*lastBall.WicketType != "retired_out" &&
		*lastBall.WicketType != "obstructing_the_field" &&
		*lastBall.WicketType != "timed_out" {
		bowlerWicket = 1
	}

	legalBallsBowled := 0
	if isLegal {
		legalBallsBowled = 1
	}

	_, err = tx.Exec(`
		UPDATE bowling_scorecards
		SET runs_conceded = runs_conceded - $1,
		    balls_bowled = balls_bowled - $2,
		    wickets = wickets - $3
		WHERE inning_id = $4 AND player_id = $5
	`, lastBall.TotalRuns, legalBallsBowled, bowlerWicket, lastBall.InningID, lastBall.BowlerID)
	if err != nil {
		return err
	}

	parsedMatchID, _ := uuid.Parse(matchID)

	_, err = tx.Exec(`
		UPDATE player_match_stats
		SET runs = runs - $1,
		    balls_faced = balls_faced - $2,
		    fours = fours - $3,
		    sixes = sixes - $4,
		    updated_at = NOW()
		WHERE match_id = $5 AND player_id = $6
	`, lastBall.RunsBat, ballsFaced, fours, sixes, parsedMatchID, lastBall.StrikerID)
	if err != nil {
		return err
	}

	_, err = tx.Exec(`
		UPDATE player_match_stats
		SET runs_conceded = runs_conceded - $1,
		    overs_bowled = overs_bowled - CASE WHEN $2 THEN 0.1 ELSE 0 END,
		    wickets = wickets - $3,
		    updated_at = NOW()
		WHERE match_id = $4 AND player_id = $5
	`, lastBall.TotalRuns, isLegal, bowlerWicket, parsedMatchID, lastBall.BowlerID)
	if err != nil {
		return err
	}

	if lastBall.Wicket && lastBall.FielderID != nil && lastBall.WicketType != nil {
		_, err = tx.Exec(`
			UPDATE player_match_stats
			SET catches = catches - CASE WHEN $1 IN ('caught', 'stumped') THEN 1 ELSE 0 END,
			    run_outs = run_outs - CASE WHEN $1 = 'run_out' THEN 1 ELSE 0 END
			WHERE match_id = $2 AND player_id = $3
		`, *lastBall.WicketType, matchID, *lastBall.FielderID)
		if err != nil {
			return err
		}
	}

	_, err = tx.Exec(`DELETE FROM deliveries WHERE id = $1`, lastBall.ID)
	if err != nil {
		return err
	}

	return tx.Commit()
}
